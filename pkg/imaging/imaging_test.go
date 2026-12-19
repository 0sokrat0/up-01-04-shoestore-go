package imaging

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"testing"
)

func pngOfSize(t *testing.T, width, height int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestFitJPEG(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		wantW, wantH  int
	}{
		{"wide image shrinks", 1200, 400, 300, 100},
		{"tall image shrinks", 400, 1200, 66, 200},
		{"small image stays", 100, 50, 100, 50},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := FitJPEG(pngOfSize(t, tc.width, tc.height), 300, 200)
			if err != nil {
				t.Fatal(err)
			}
			img, err := jpeg.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if got := img.Bounds(); got.Dx() != tc.wantW || got.Dy() != tc.wantH {
				t.Errorf("size = %dx%d, want %dx%d", got.Dx(), got.Dy(), tc.wantW, tc.wantH)
			}
		})
	}
}

func TestFitJPEGRejectsNonImage(t *testing.T) {
	if _, err := FitJPEG([]byte("not an image"), 300, 200); err == nil {
		t.Error("FitJPEG accepted a non-image")
	}
}
