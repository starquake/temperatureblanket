// Command blanket serves the temperature blanket.
//
//	blanket                 run the server
//	blanket hash-password   read a password from stdin, print its hash
//	blanket backup          make today's snapshot now
//	blanket health          ask the running server whether it is well
package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/starquake/temperatureblanket/internal/backup"
	"github.com/starquake/temperatureblanket/internal/pictures"
	"github.com/starquake/temperatureblanket/internal/server"
	"github.com/starquake/temperatureblanket/internal/store"
	"github.com/starquake/temperatureblanket/internal/weather"
	"github.com/starquake/temperatureblanket/internal/web"
)

const (
	keepBackups  = 14
	tickInterval = 10 * time.Minute
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])

	stop()

	if err != nil {
		slog.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}

	return fallback
}

func run(ctx context.Context, args []string) error {
	command := ""
	if len(args) > 0 {
		command = args[0]
	}

	switch command {
	case "", "backup":
	case "hash-password":
		return hashPassword()
	case "health":
		return health(ctx)
	default:
		return fmt.Errorf("unknown command %q", command)
	}

	dir := env("BLANKET_DATA_DIR", "data")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("data folder: %w", err)
	}

	db, err := store.Open(ctx, filepath.Join(dir, "blanket.sqlite"))
	if err != nil {
		return err
	}
	defer db.Close()

	backups := &backup.Backup{Store: db, Dir: filepath.Join(dir, "backups"), Keep: keepBackups}
	if command == "backup" {
		return backups.Run(ctx, time.Now())
	}

	folder, err := pictures.Open(filepath.Join(dir, "pictures"))
	if err != nil {
		return err
	}
	defer folder.Close()

	return serve(ctx, db, folder, backups)
}

func serve(ctx context.Context, db *store.Store, folder *pictures.Folder, backups *backup.Backup) error {
	year, err := strconv.Atoi(env("BLANKET_YEAR", "2027"))
	if err != nil {
		return fmt.Errorf("BLANKET_YEAR: %w", err)
	}

	hash := []byte(os.Getenv("BLANKET_PASSWORD_HASH"))
	if _, err = bcrypt.Cost(hash); err != nil {
		return fmt.Errorf("BLANKET_PASSWORD_HASH: %w (make one with: blanket hash-password)", err)
	}

	username := strings.TrimSpace(os.Getenv("BLANKET_USERNAME"))
	if username == "" {
		return errors.New("BLANKET_USERNAME is not set")
	}

	latitude, err := degrees("BLANKET_LATITUDE", 90)
	if err != nil {
		return err
	}

	longitude, err := degrees("BLANKET_LONGITUDE", 180)
	if err != nil {
		return err
	}

	app := &server.Server{
		Store: db, Pictures: folder, Files: web.Files(), Year: year,
		Username: username, PasswordHash: hash,
		Secure: env("BLANKET_COOKIE_SECURE", "true") == "true",
		Now:    time.Now, LastBackup: backups.Last,
	}
	srv := &http.Server{Addr: env("BLANKET_ADDR", ":8080"), Handler: app.Handler(), ReadHeaderTimeout: 10 * time.Second}

	client := &weather.Client{
		HTTP: &http.Client{Timeout: 30 * time.Second}, URL: env("BLANKET_WEATHER_URL", weather.URL),
		Latitude: latitude, Longitude: longitude,
	}
	updater := &weather.Updater{Client: client, Store: db, Year: year}

	go func() {
		for {
			if err := updater.Update(ctx, time.Now()); err != nil {
				slog.ErrorContext(ctx, "temperatures not updated, trying again later", "error", err)
			}

			if ran, err := backups.RunIfDue(ctx, time.Now()); err != nil {
				slog.ErrorContext(ctx, "backup failed, trying again later", "error", err)
			} else if ran {
				slog.InfoContext(ctx, "backup made", "date", backups.Last())
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(tickInterval):
			}
		}
	}()

	go func() {
		<-ctx.Done()

		timeout, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		_ = srv.Shutdown(timeout)
	}()

	slog.InfoContext(ctx, "serving", "address", srv.Addr, "year", year)

	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

// degrees reads a coordinate. There is no default: a wrong place would give
// believable but wrong temperatures.
func degrees(name string, limit float64) (string, error) {
	value := strings.TrimSpace(os.Getenv(name))
	if number, err := strconv.ParseFloat(value, 64); err != nil || !(math.Abs(number) <= limit) {
		return "", fmt.Errorf("%s: want degrees such as 52.10, not %q", name, value)
	}

	return value, nil
}

func hashPassword() error {
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')

	password := strings.TrimRight(line, "\r\n")
	if password == "" { // a last line without its end is fine, no password isn't
		return errors.Join(errors.New("no password on stdin"), err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash: %w", err)
	}

	fmt.Println(string(hash))

	return nil
}

func health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/healthz", nil)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("health: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health: %s", res.Status)
	}

	return nil
}
