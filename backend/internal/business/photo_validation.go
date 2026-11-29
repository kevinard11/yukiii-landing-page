package business

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

const (
	maxPhotoSizeBytes = 10 << 20
	maxSVGSizeBytes   = 1 << 20
	svgNamespace      = "http://www.w3.org/2000/svg"
)

var supportedPhotoExtensions = map[string]string{
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
}

var safeSVGElements = map[string]bool{
	"svg": true, "g": true, "path": true, "rect": true, "circle": true,
	"ellipse": true, "line": true, "polyline": true, "polygon": true,
	"text": true, "tspan": true, "defs": true, "linearGradient": true,
	"radialGradient": true, "stop": true, "title": true, "desc": true,
}

var safeSVGAttributes = map[string]bool{
	"xmlns": true, "id": true, "viewBox": true, "width": true, "height": true,
	"x": true, "y": true, "x1": true, "y1": true, "x2": true, "y2": true,
	"cx": true, "cy": true, "r": true, "rx": true, "ry": true, "d": true,
	"points": true, "fill": true, "fill-rule": true, "fill-opacity": true,
	"stroke": true, "stroke-width": true, "stroke-linecap": true,
	"stroke-linejoin": true, "stroke-opacity": true, "opacity": true,
	"transform": true, "offset": true, "stop-color": true, "stop-opacity": true,
	"gradientUnits": true, "gradientTransform": true, "font-size": true,
	"font-family": true, "font-weight": true, "text-anchor": true,
	"dominant-baseline": true,
}

// validatePhotoFile Memeriksa ekstensi, MIME type, ukuran, dan isi file foto.
func validatePhotoFile(filename string, data []byte) (string, string, error) {
	extension := strings.ToLower(path.Ext(filename))
	contentType, ok := supportedPhotoExtensions[extension]
	if !ok {
		return "", "", fmt.Errorf("ekstensi file gambar tidak didukung")
	}
	valid := false
	switch extension {
	case ".jpg", ".jpeg":
		valid = len(data) >= 3 && bytes.Equal(data[:3], []byte{0xff, 0xd8, 0xff})
	case ".png":
		valid = len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	case ".gif":
		valid = len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a")
	case ".webp":
		valid = len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	case ".svg":
		if len(data) > maxSVGSizeBytes {
			return "", "", fmt.Errorf("ukuran SVG melebihi 1 MiB")
		}
		if err := validateSafeSVG(data); err != nil {
			return "", "", err
		}
		valid = true
	}
	if !valid {
		return "", "", fmt.Errorf("ekstensi dan isi file gambar tidak cocok")
	}
	return extension, contentType, nil
}

// validateSafeSVG allows static vector shapes and text while rejecting script,
// event handlers, embedded content, external references, styles, and DTDs.
func validateSafeSVG(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	depth := 0
	rootSeen := false
	rootClosed := false
	rootNamespaceSeen := false
	tokenCount := 0

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("SVG bukan XML valid: %w", err)
		}
		tokenCount++
		if tokenCount > 100000 {
			return fmt.Errorf("SVG memiliki terlalu banyak elemen")
		}

		switch value := token.(type) {
		case xml.StartElement:
			if rootClosed {
				return fmt.Errorf("SVG memiliki lebih dari satu root element")
			}
			depth++
			if depth > 64 {
				return fmt.Errorf("struktur SVG terlalu dalam")
			}
			if !safeSVGElements[value.Name.Local] || value.Name.Space != svgNamespace {
				return fmt.Errorf("element SVG %q tidak diizinkan", value.Name.Local)
			}
			if depth == 1 {
				if rootSeen || value.Name.Local != "svg" {
					return fmt.Errorf("root SVG tidak valid")
				}
				rootSeen = true
			}
			for _, attribute := range value.Attr {
				if attribute.Name.Space != "" || !safeSVGAttributes[attribute.Name.Local] {
					return fmt.Errorf("atribut SVG %q tidak diizinkan", attribute.Name.Local)
				}
				if attribute.Name.Local == "xmlns" {
					if depth != 1 || attribute.Value != svgNamespace {
						return fmt.Errorf("namespace SVG tidak valid")
					}
					rootNamespaceSeen = true
					continue
				}
				if (attribute.Name.Local == "width" || attribute.Name.Local == "height") && !safeSVGDimension(attribute.Value) {
					return fmt.Errorf("dimensi SVG tidak valid atau terlalu besar")
				}
				if containsUnsafeSVGValue(attribute.Value) {
					return fmt.Errorf("atribut SVG berisi referensi atau konten aktif")
				}
			}
		case xml.EndElement:
			depth--
			if depth < 0 {
				return fmt.Errorf("struktur SVG tidak valid")
			}
			if depth == 0 {
				rootClosed = true
			}
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(value)) != "" {
				return fmt.Errorf("teks di luar SVG tidak diizinkan")
			}
		case xml.Directive:
			return fmt.Errorf("directive dan DTD SVG tidak diizinkan")
		case xml.ProcInst:
			if value.Target != "xml" || rootSeen {
				return fmt.Errorf("processing instruction SVG tidak diizinkan")
			}
		}
	}
	if !rootSeen || !rootClosed || depth != 0 || !rootNamespaceSeen {
		return fmt.Errorf("dokumen SVG tidak lengkap atau namespace tidak tersedia")
	}
	return nil
}

// safeSVGDimension Memastikan dimensi SVG berada dalam batas yang aman.
func safeSVGDimension(value string) bool {
	units := []struct {
		suffix string
		factor float64
	}{
		{"px", 1}, {"pt", 96.0 / 72}, {"pc", 16}, {"mm", 96.0 / 25.4},
		{"cm", 96.0 / 2.54}, {"in", 96}, {"em", 16}, {"ex", 8},
	}
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "%") {
		percentage, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
		return err == nil && percentage > 0 && percentage <= 100
	}
	factor := 1.0
	for _, unit := range units {
		if strings.HasSuffix(value, unit.suffix) {
			factor = unit.factor
			value = strings.TrimSuffix(value, unit.suffix)
			break
		}
	}
	dimension, err := strconv.ParseFloat(value, 64)
	return err == nil && dimension > 0 && dimension*factor <= 8192
}

// containsUnsafeSVGValue Mendeteksi nilai SVG yang dapat memuat konten berbahaya.
func containsUnsafeSVGValue(value string) bool {
	lower := strings.ToLower(value)
	for _, marker := range []string{"javascript:", "data:", "http:", "https:", "file:", "url(", "expression", "@import"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}
