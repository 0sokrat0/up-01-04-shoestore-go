package photo

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func pngOfSize(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for x := 0; x < width; x++ {
		img.Set(x, 0, color.White)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestPrepareShrinksKeepingProportions(t *testing.T) {
	data, err := Prepare(pngOfSize(t, 1200, 400))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds(); got.Dx() != 300 || got.Dy() != 100 {
		t.Errorf("size = %dx%d, want 300x100", got.Dx(), got.Dy())
	}
}

func TestPrepareKeepsSmallImages(t *testing.T) {
	data, err := Prepare(pngOfSize(t, 100, 50))
	if err != nil {
		t.Fatal(err)
	}
	img, _ := jpeg.Decode(bytes.NewReader(data))
	if got := img.Bounds(); got.Dx() != 100 || got.Dy() != 50 {
		t.Errorf("size = %dx%d, want 100x50", got.Dx(), got.Dy())
	}
}

func TestPrepareRejectsNonImage(t *testing.T) {
	if _, err := Prepare([]byte("not an image")); err == nil {
		t.Error("Prepare accepted a non-image")
	}
}
