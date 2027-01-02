package pictures_test

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"io/fs"
	"testing"

	"github.com/starquake/temperatureblanket/internal/pictures"
)

func picture(t *testing.T, width, height int) []byte {
	t.Helper()

	var out bytes.Buffer
	if err := jpeg.Encode(&out, image.NewRGBA(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}

	return out.Bytes()
}

func TestSaveAndRemove(t *testing.T) {
	t.Parallel()

	folder, err := pictures.Open(t.TempDir() + "/pictures")
	if err != nil {
		t.Fatal(err)
	}
	defer folder.Close()

	data := picture(t, 1200, 1600)

	name, err := folder.Save("2027-01-02", data)
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{name + ".jpg", name + "-small.jpg"} {
		if !pictures.IsFile(file) {
			t.Errorf("%s isn't served", file)
		}
	}

	if got, err := fs.ReadFile(folder.FS(), name+".jpg"); err != nil || !bytes.Equal(got, data) {
		t.Errorf("the picture changed: %d bytes, %v", len(got), err)
	}

	small, err := fs.ReadFile(folder.FS(), name+"-small.jpg")
	if err != nil {
		t.Fatal(err)
	}

	if size, err := jpeg.DecodeConfig(bytes.NewReader(small)); err != nil || size.Width != 180 || size.Height != 240 {
		t.Errorf("small copy is %dx%d, %v", size.Width, size.Height, err)
	}

	for range 2 { // the second time there is nothing left to remove
		if err := folder.Remove(name); err != nil {
			t.Fatal(err)
		}
	}

	if left, err := fs.ReadDir(folder.FS(), "."); err != nil || len(left) != 0 {
		t.Errorf("left behind: %v, %v", left, err)
	}
}

func TestRefusesOtherFiles(t *testing.T) {
	t.Parallel()

	folder, err := pictures.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer folder.Close()

	whole := picture(t, 100, 100)
	for name, data := range map[string][]byte{
		"text": []byte("<script>"), "empty": nil, "half": whole[:len(whole)/2], "huge": picture(t, 2501, 1),
	} {
		if _, err := folder.Save("2027-01-02", data); !errors.Is(err, pictures.ErrNotPicture) {
			t.Errorf("%s: %v, want ErrNotPicture", name, err)
		}
	}

	for _, name := range []string{".", "..", "", "../blanket.sqlite", "2027-01-02-abc", "2027-01-02-abc.sqlite"} {
		if pictures.IsFile(name) {
			t.Errorf("%q would be served", name)
		}
	}
}
