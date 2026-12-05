package business

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"
)

func TestValidateImageContent(t *testing.T) {
	var pngFile, gifFile bytes.Buffer
	if err := png.Encode(&pngFile, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	frame := image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White})
	if err := gif.EncodeAll(&gifFile, &gif.GIF{Image: []*image.Paletted{frame, frame}, Delay: []int{1, 1}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		data []byte
		ok   bool
	}{
		{"valid.png", pngFile.Bytes(), true},
		{"animated.gif", gifFile.Bytes(), true},
		{"truncated.png", pngFile.Bytes()[:36], false},
		{"mismatch.jpg", pngFile.Bytes(), false},
		{"static.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20"><circle cx="10" cy="10" r="3"/></svg>`), true},
		{"oversize.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 8192 8192"/>`), false},
		{"unsupported.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><foreignObject/></svg>`), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, err := validatePhotoFile(tc.name, tc.data); (err == nil) != tc.ok {
				t.Fatalf("validasi = %v, ingin diterima = %v", err, tc.ok)
			}
		})
	}
}
