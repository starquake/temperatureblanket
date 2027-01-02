// Package server serves the client and its API.
package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/starquake/temperatureblanket/internal/blanket"
	"github.com/starquake/temperatureblanket/internal/pictures"
	"github.com/starquake/temperatureblanket/internal/store"
)

const (
	cookieName  = "blanket_session"
	sessionAge  = 400 * 24 * time.Hour // the longest browsers keep a cookie
	failWindow  = 15 * time.Minute
	maxFails    = 5  // per address
	maxFailsAll = 50 // for everyone together
	maxBody     = 64 << 10
)

// Server handles requests.
type Server struct {
	Store        *store.Store
	Pictures     *pictures.Folder
	Files        fs.FS
	Year         int // of the blanket; see blanket.YearAt
	Username     string
	PasswordHash []byte
	// Secure marks the cookie for HTTPS only. Behind Caddy: true.
	Secure bool
	// Now is the clock, LastBackup the date of the newest snapshot.
	Now        func() time.Time
	LastBackup func() string

	mu    sync.Mutex
	fails map[string][]time.Time
}

type day struct {
	Date string  `json:"date"`
	Temp float64 `json:"temp"`
	Band int     `json:"band"`
	Done bool    `json:"done"`
	// Picture is at /api/pictures/<name>.jpg, and -small.jpg for in a list.
	Picture string `json:"picture,omitempty"`
}

type state struct {
	Start      string         `json:"start"`
	End        string         `json:"end"`
	Practice   bool           `json:"practice"` // the year before the blanket's
	Yarns      []blanket.Yarn `json:"yarns"`
	Days       []day          `json:"days"`
	LastBackup string         `json:"lastBackup"`
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("POST /login", s.login)
	mux.HandleFunc("POST /logout", s.logout)
	mux.HandleFunc("GET /api/state", s.private(s.getState))
	mux.HandleFunc("POST /api/ticks", s.private(s.tick))
	mux.HandleFunc("PUT /api/days/{date}/picture", s.private(s.addPicture))
	mux.HandleFunc("DELETE /api/days/{date}/picture", s.private(s.removePicture))
	mux.HandleFunc("GET /api/pictures/{file}", s.private(s.getPicture))
	mux.Handle("GET /", s.static())

	// Refuses state-changing requests that come from other sites.
	return headers(http.NewCrossOriginProtection().Handler(mux))
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Robots-Tag", "noindex")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) static() http.Handler {
	files := http.FileServerFS(s.Files)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/assets/") { // hashed names
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}

		files.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		fail(w, r, err)

		return
	}

	_, _ = w.Write([]byte("ok\n"))
}

// address is who tries to log in. Caddy on the host is the only way in and
// sets X-Forwarded-For; its last entry is the one Caddy added.
func address(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")

		return strings.TrimSpace(parts[len(parts)-1])
	}

	host, _, _ := net.SplitHostPort(r.RemoteAddr)

	return host
}

// allowed counts a login attempt, and refuses it after too many. The password
// may be a simple one, so guessing has to be slow. A good login clears the count.
func (s *Server) allowed(who string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now, total := s.Now(), 0
	recent := map[string][]time.Time{}

	for key, times := range s.fails {
		for _, at := range times {
			if now.Sub(at) < failWindow {
				recent[key] = append(recent[key], at)
				total++
			}
		}
	}

	s.fails = recent
	if len(recent[who]) >= maxFails || total >= maxFailsAll {
		return false
	}

	recent[who] = append(recent[who], now)

	return true
}

// login takes a plain HTML form and answers with a redirect: that is what makes
// iOS offer to save the password.
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	who := address(r)

	if !s.allowed(who) {
		http.Redirect(w, r, "/?login=wait", http.StatusSeeOther)

		return
	}

	name := strings.ToLower(strings.TrimSpace(r.PostFormValue("username")))
	nameOK := subtle.ConstantTimeCompare([]byte(name), []byte(strings.ToLower(s.Username))) == 1
	passwordOK := bcrypt.CompareHashAndPassword(s.PasswordHash, []byte(r.PostFormValue("password"))) == nil

	if !nameOK || !passwordOK {
		slog.WarnContext(r.Context(), "login failed", "address", who)
		http.Redirect(w, r, "/?login=failed", http.StatusSeeOther)

		return
	}

	s.mu.Lock()
	delete(s.fails, who)
	s.mu.Unlock()

	token, now := rand.Text(), s.Now()
	if err := s.Store.AddSession(r.Context(), token, now, now.Add(sessionAge)); err != nil {
		fail(w, r, err)

		return
	}

	s.setCookie(w, token, int(sessionAge.Seconds()))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := s.Store.DeleteSession(r.Context(), cookie.Value); err != nil {
			fail(w, r, err)

			return
		}
	}

	s.setCookie(w, "", -1)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) setCookie(w http.ResponseWriter, value string, age int) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure is a setting: only plain HTTP on localhost turns it off
		Name: cookieName, Value: value, Path: "/", MaxAge: age,
		HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) private(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie(cookieName)
		if err != nil {
			http.Error(w, "log in first", http.StatusUnauthorized)

			return
		}

		ok, err := s.Store.HasSession(r.Context(), cookie.Value, s.Now())
		if err != nil {
			fail(w, r, err)

			return
		}

		if !ok {
			http.Error(w, "log in first", http.StatusUnauthorized)

			return
		}

		next(w, r)
	}
}

func (s *Server) getState(w http.ResponseWriter, r *http.Request) {
	year := blanket.YearAt(s.Year, s.Now())
	start := blanket.Start(year).Format(blanket.DateFormat)
	end := blanket.End(year).Format(blanket.DateFormat)

	stored, err := s.Store.Days(r.Context(), start, end)
	if err != nil {
		fail(w, r, err)

		return
	}

	out := state{Start: start, End: end, Practice: year != s.Year, Yarns: blanket.Yarns, Days: make([]day, 0, len(stored)), LastBackup: s.LastBackup()}
	for _, d := range stored {
		out.Days = append(out.Days, day{d.Date, d.Temp, blanket.Band(d.Temp), d.Done, d.Picture})
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(out); err != nil {
		slog.ErrorContext(r.Context(), "write state", "error", err)
	}
}

func (s *Server) tick(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Dates []string `json:"dates"`
		Done  bool     `json:"done"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&body); err != nil || len(body.Dates) == 0 {
		http.Error(w, "bad request", http.StatusBadRequest)

		return
	}

	err := s.Store.SetDone(r.Context(), body.Dates, body.Done, s.Now())
	if errors.Is(err, store.ErrNoDay) {
		http.Error(w, "day has no temperature yet", http.StatusConflict)

		return
	}

	if err != nil {
		fail(w, r, err)

		return
	}

	s.getState(w, r)
}

func (s *Server) addPicture(w http.ResponseWriter, r *http.Request) {
	date := r.PathValue("date")
	if _, err := time.Parse(blanket.DateFormat, date); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)

		return
	}

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, pictures.MaxBytes))
	if err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			http.Error(w, "picture too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "bad request", http.StatusBadRequest)
		}

		return
	}

	name, err := s.Pictures.Save(date, data)
	if errors.Is(err, pictures.ErrNotPicture) {
		http.Error(w, "not a picture", http.StatusUnsupportedMediaType)

		return
	}

	if err != nil {
		fail(w, r, err)

		return
	}

	if !s.setPicture(w, r, date, name) {
		s.forget(r, name)
	}
}

func (s *Server) removePicture(w http.ResponseWriter, r *http.Request) {
	s.setPicture(w, r, r.PathValue("date"), "")
}

// setPicture answers with the new state, and tells whether the day was changed.
func (s *Server) setPicture(w http.ResponseWriter, r *http.Request, date, name string) bool {
	old, err := s.Store.SetPicture(r.Context(), date, name)
	if errors.Is(err, store.ErrNoDay) {
		http.Error(w, "day has no temperature yet", http.StatusConflict)

		return false
	}

	if err != nil {
		fail(w, r, err)

		return false
	}

	if old != "" {
		s.forget(r, old)
	}

	s.getState(w, r)

	return true
}

// forget deletes a picture no day has any more. When that fails only some space
// is lost, so the request goes on.
func (s *Server) forget(r *http.Request, name string) {
	if err := s.Pictures.Remove(name); err != nil {
		slog.ErrorContext(r.Context(), "picture not deleted", "name", name, "error", err)
	}
}

func (s *Server) getPicture(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if !pictures.IsFile(file) {
		http.NotFound(w, r)

		return
	}

	if _, err := fs.Stat(s.Pictures.FS(), file); err != nil {
		http.NotFound(w, r)

		return
	}

	// Another picture has another name.
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	http.ServeFileFS(w, r, s.Pictures.FS(), file)
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	slog.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "error", err)
	http.Error(w, "something went wrong", http.StatusInternalServerError)
}
