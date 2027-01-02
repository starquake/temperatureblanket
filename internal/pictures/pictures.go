// Package pictures keeps the pictures of the days as files, each with a small
// copy for in a list. They are outside the database, so that its 14 snapshots
// don't each hold all of them.
package pictures

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"io/fs"
	"os"
	"regexp"
	"strings"

	"golang.org/x/image/draw"
)

const (
	// MaxBytes is what a picture may weigh. The client makes it fit; Caddy on
	// zoot refuses more than this too.
	MaxBytes = 1_000_000

	maxSide      = 2500 // pixels; the client sends 1600 at most
	smallSide    = 240
	smallQuality = 80
	smallSuffix  = "-small"
	extension    = ".jpg"
)

// ErrNotPicture means that the data isn't a picture this package takes.
var ErrNotPicture = errors.New("not a JPEG picture of a reasonable size")

// The names Save makes, with the extension, big and small.
var fileName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-[a-z2-7]+(-small)?\.jpg$`)

// Folder holds the pictures.
type Folder struct{ root *os.Root }

// Open opens the folder, and makes it when it is missing.
func Open(path string) (*Folder, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, fmt.Errorf("pictures folder: %w", err)
	}

	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("pictures folder: %w", err)
	}

	return &Folder{root}, nil
}

// Close closes the folder.
func (f *Folder) Close() error {
	if err := f.root.Close(); err != nil {
		return fmt.Errorf("close pictures folder: %w", err)
	}

	return nil
}

// FS returns the files, to serve those that IsFile accepts.
func (f *Folder) FS() fs.FS { return f.root.FS() }

// IsFile tells whether a file name is one of a picture.
func IsFile(name string) bool { return fileName.MatchString(name) }

// Save stores a picture of a date and its small copy, and returns the name they
// go by. Every picture gets a new name, so browsers may keep them forever.
func (f *Folder) Save(date string, data []byte) (string, error) {
	config, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width > maxSide || config.Height > maxSide {
		return "", errors.Join(ErrNotPicture, err)
	}

	picture, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return "", errors.Join(ErrNotPicture, err)
	}

	var small bytes.Buffer
	if err := jpeg.Encode(&small, shrink(picture), &jpeg.Options{Quality: smallQuality}); err != nil {
		return "", fmt.Errorf("make small picture: %w", err)
	}

	name := date + "-" + strings.ToLower(rand.Text())
	if err := f.write(name+smallSuffix+extension, small.Bytes()); err != nil {
		return "", err
	}

	if err := f.write(name+extension, data); err != nil {
		return "", errors.Join(err, f.Remove(name))
	}

	return name, nil
}

func shrink(picture image.Image) image.Image {
	from := picture.Bounds()
	scale := min(1, float64(smallSide)/float64(max(from.Dx(), from.Dy())))
	to := image.Rect(0, 0, max(1, int(float64(from.Dx())*scale)), max(1, int(float64(from.Dy())*scale)))
	small := image.NewRGBA(to)
	draw.CatmullRom.Scale(small, to, picture, from, draw.Src, nil)

	return small
}

// write makes sure that the file is complete before the database names it.
func (f *Folder) write(name string, data []byte) error {
	file, err := f.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("make picture: %w", err)
	}

	_, err = file.Write(data)
	if err = errors.Join(err, file.Sync(), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("write picture: %w", err), f.root.Remove(name))
	}

	return nil
}

// Remove deletes a picture and its small copy. One that is gone is fine.
func (f *Folder) Remove(name string) error {
	for _, file := range []string{name + extension, name + smallSuffix + extension} {
		if err := f.root.Remove(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove picture: %w", err)
		}
	}

	return nil
}
