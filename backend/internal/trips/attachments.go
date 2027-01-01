package trips

import (
	"encoding/base64"
	"image/jpeg"
	"math"
	"net/url"
	"strings"
)

type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

func (i Item) validAttachments() bool {
	if p := i.Point; p != nil && !(math.Abs(p.Lat) <= 90 && math.Abs(p.Lng) <= 180) {
		return false
	}
	if i.Link != "" {
		u, err := url.Parse(i.Link)
		if err != nil || len(i.Link) > 2048 || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
			return false
		}
	}
	if i.Photo == "" {
		return true
	}
	// Hanya pratinjau JPEG kecil agar penyimpanan seluruh agenda tetap ringan.
	data, ok := strings.CutPrefix(i.Photo, "data:image/jpeg;base64,")
	if !ok || len(i.Photo) > 80000 || strings.ContainsAny(data, "\r\n") {
		return false
	}
	cfg, err := jpeg.DecodeConfig(base64.NewDecoder(base64.StdEncoding, strings.NewReader(data)))
	return err == nil && cfg.Width <= 800 && cfg.Height <= 800
}
