package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/starquake/temperatureblanket/internal/pictures"
	"github.com/starquake/temperatureblanket/internal/server"
	"github.com/starquake/temperatureblanket/internal/store"
)

type app struct {
	t      *testing.T
	url    string
	client *http.Client
	now    *time.Time
}

func newApp(t *testing.T) *app {
	t.Helper()

	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}

	if err := db.SaveTemps(t.Context(), map[string]float64{"2027-01-01": -1, "2027-01-02": 4, "2026-12-31": 9}); err != nil {
		t.Fatal(err)
	}

	folder, err := pictures.Open(filepath.Join(t.TempDir(), "pictures"))
	if err != nil {
		t.Fatal(err)
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("test wol"), bcrypt.MinCost)
	now := time.Date(2027, 1, 3, 9, 0, 0, 0, time.UTC)
	s := &server.Server{
		Store: db, Pictures: folder, Year: 2027, Username: "Knitter", PasswordHash: hash,
		Files: fstest.MapFS{"index.html": {Data: []byte("page")}},
		Now:   func() time.Time { return now }, LastBackup: func() string { return "2027-01-03" },
	}
	srv := httptest.NewServer(s.Handler())

	t.Cleanup(func() { srv.Close(); _ = folder.Close(); _ = db.Close() })

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	return &app{t, srv.URL, client, &now}
}

func (a *app) do(method, path, contentType, body string, header ...string) (int, string, http.Header) {
	a.t.Helper()

	req, _ := http.NewRequestWithContext(a.t.Context(), method, a.url+path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)

	for i := 0; i < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}

	res, err := a.client.Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()

	out, _ := io.ReadAll(res.Body)

	return res.StatusCode, string(out), res.Header
}

func (a *app) login(name, password string, header ...string) string {
	a.t.Helper()
	_, _, h := a.do("POST", "/login", "application/x-www-form-urlencoded",
		url.Values{"username": {name}, "password": {password}}.Encode(), header...)

	return h.Get("Location")
}

func TestTicking(t *testing.T) {
	t.Parallel()

	a := newApp(t)

	for _, route := range []string{"GET /api/state", "POST /api/ticks"} {
		method, path, _ := strings.Cut(route, " ")
		if code, _, _ := a.do(method, path, "application/json", `{"dates":["2027-01-01"],"done":true}`); code != http.StatusUnauthorized {
			t.Errorf("%s without login: %d", path, code)
		}
	}

	if got := a.login(" knitter", "test wol"); got != "/" {
		t.Fatalf("login went to %q", got)
	}

	code, body, _ := a.do("POST", "/api/ticks", "application/json", `{"dates":["2027-01-02"],"done":true}`)

	var got struct {
		Days []struct {
			Band int  `json:"band"`
			Done bool `json:"done"`
		} `json:"days"`
		Yarns []struct {
			Name string `json:"name"`
		} `json:"yarns"`
		LastBackup string `json:"lastBackup"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("%d %s: %v", code, body, err)
	}

	if len(got.Days) != 2 || got.Days[0].Done || got.Days[0].Band != 0 || !got.Days[1].Done || got.Days[1].Band != 2 ||
		len(got.Yarns) != 8 || got.LastBackup != "2027-01-03" {
		t.Errorf("state = %+v", got)
	}

	// One unknown day: nothing is ticked.
	if code, _, _ := a.do("POST", "/api/ticks", "application/json", `{"dates":["2027-01-01","2027-01-03"],"done":true}`); code != http.StatusConflict {
		t.Errorf("ticking the future: %d", code)
	}

	if _, body, _ := a.do("GET", "/api/state", "", ""); strings.Count(body, `"done":true`) != 1 {
		t.Errorf("after a refused tick: %s", body)
	}

	if code, _, _ := a.do("POST", "/api/ticks", "application/json", `{"dates":["2027-01-02"],"done":false}`,
		"Origin", "https://evil.example"); code != http.StatusForbidden {
		t.Errorf("tick from another site: %d", code)
	}

	a.do("POST", "/logout", "", "")

	if code, _, _ := a.do("GET", "/api/state", "", ""); code != http.StatusUnauthorized {
		t.Errorf("after logout: %d", code)
	}
}

func TestPictures(t *testing.T) {
	t.Parallel()

	a := newApp(t)

	const day = "/api/days/2027-01-02/picture"

	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 40, 30)), nil); err != nil {
		t.Fatal(err)
	}

	picture := buffer.String()

	put := func(path, body string, want int, header ...string) string {
		t.Helper()

		code, body, _ := a.do("PUT", path, "image/jpeg", body, header...)
		if code != want {
			t.Errorf("PUT %s: %d %s, want %d", path, code, body, want)
		}

		var got struct {
			Days []struct {
				Picture string `json:"picture"`
			} `json:"days"`
		}
		if code != http.StatusOK || json.Unmarshal([]byte(body), &got) != nil || len(got.Days) != 2 || got.Days[0].Picture != "" {
			return ""
		}

		return "/api/pictures/" + got.Days[1].Picture
	}

	put(day, picture, http.StatusUnauthorized)

	if got := a.login("knitter", "test wol"); got != "/" {
		t.Fatalf("login went to %q", got)
	}

	put(day, "not a picture", http.StatusUnsupportedMediaType)
	put(day, strings.Repeat("x", pictures.MaxBytes+1), http.StatusRequestEntityTooLarge)
	put("/api/days/2027-01-03/picture", picture, http.StatusConflict)
	put("/api/days/..%2Fx/picture", picture, http.StatusBadRequest)
	put(day, picture, http.StatusForbidden, "Origin", "https://evil.example")

	first := put(day, picture, http.StatusOK)
	if code, body, h := a.do("GET", first+".jpg", "", ""); code != http.StatusOK || body != picture ||
		h.Get("Content-Type") != "image/jpeg" || !strings.HasPrefix(h.Get("Cache-Control"), "private,") {
		t.Errorf("first picture: %d, %d bytes, %v", code, len(body), h)
	}

	second := put(day, picture, http.StatusOK)
	get := func(path string, want int) {
		t.Helper()

		if code, _, _ := a.do("GET", path, "", ""); code != want {
			t.Errorf("GET %s: %d, want %d", path, code, want)
		}
	}

	get(first+".jpg", http.StatusNotFound) // replaced
	get(second+"-small.jpg", http.StatusOK)
	get("/api/pictures/..%2Fdb.sqlite", http.StatusNotFound)

	if code, body, _ := a.do("DELETE", day, "", ""); code != http.StatusOK || strings.Contains(body, "picture") {
		t.Errorf("remove: %d %s", code, body)
	}

	get(second+".jpg", http.StatusNotFound)

	third := put(day, picture, http.StatusOK)

	a.do("POST", "/logout", "", "")
	get(third+".jpg", http.StatusUnauthorized)
}

func TestLoginLimit(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	for range 5 {
		if got := a.login("knitter", "nope"); got != "/?login=failed" {
			t.Fatalf("wrong password went to %q", got)
		}
	}

	if got := a.login("knitter", "test wol"); got != "/?login=wait" {
		t.Errorf("sixth attempt went to %q", got)
	}

	if got := a.login("knitter", "test wol", "X-Forwarded-For", "1.2.3.4, 5.6.7.8"); got != "/" {
		t.Errorf("another address went to %q", got)
	}

	*a.now = a.now.Add(16 * time.Minute)

	if got := a.login("knitter", "test wol"); got != "/" {
		t.Errorf("after the wait went to %q", got)
	}
}

// Until the blanket's year starts, the app shows the year before. Its ticks
// don't show in the new year.
func TestPracticeYear(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	*a.now = time.Date(2026, 12, 31, 22, 0, 0, 0, time.UTC)

	if got := a.login("knitter", "test wol"); got != "/" {
		t.Fatalf("login went to %q", got)
	}

	if code, _, _ := a.do("POST", "/api/ticks", "application/json", `{"dates":["2026-12-31"],"done":true}`); code != http.StatusNoContent && code != http.StatusOK {
		t.Fatalf("tick: %d", code)
	}

	type state struct {
		Start    string `json:"start"`
		Practice bool   `json:"practice"`
		Days     []struct {
			Done bool `json:"done"`
		} `json:"days"`
	}

	get := func() (s state) {
		_, body, _ := a.do("GET", "/api/state", "", "")
		if err := json.Unmarshal([]byte(body), &s); err != nil {
			t.Fatal(err)
		}

		return s
	}

	if s := get(); s.Start != "2026-01-01" || !s.Practice || len(s.Days) != 1 || !s.Days[0].Done {
		t.Errorf("in 2026: %+v", s)
	}

	*a.now = time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC) // midnight in the Netherlands

	if s := get(); s.Start != "2027-01-01" || s.Practice || len(s.Days) != 2 || s.Days[0].Done || s.Days[1].Done {
		t.Errorf("in 2027: %+v", s)
	}
}

// Requests come in at the same time, also while someone else logs in. This test
// is for the race detector (make test-backend runs with it).
func TestAtTheSameTime(t *testing.T) {
	t.Parallel()

	a := newApp(t)
	if got := a.login("knitter", "test wol"); got != "/" {
		t.Fatalf("login went to %q", got)
	}

	var wg sync.WaitGroup

	for i := range 20 {
		wg.Go(func() {
			if code, _, _ := a.do("GET", "/api/state", "", ""); code != http.StatusOK {
				t.Errorf("state: %d", code)
			}
		})
		wg.Go(func() {
			body := fmt.Sprintf(`{"dates":["2027-01-01"],"done":%t}`, i%2 == 0)
			if code, _, _ := a.do("POST", "/api/ticks", "application/json", body); code != http.StatusOK {
				t.Errorf("tick: %d", code)
			}
		})
		wg.Go(func() {
			from := fmt.Sprintf("10.0.0.%d", i)
			if code, _, _ := a.do("POST", "/login", "application/x-www-form-urlencoded", "username=x&password=y",
				"X-Forwarded-For", from); code != http.StatusSeeOther {
				t.Errorf("login: %d", code)
			}
		})
	}

	wg.Wait()
}
