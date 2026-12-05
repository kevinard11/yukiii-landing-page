package business

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"strconv"
	"strings"

	_ "golang.org/x/image/webp"
)

const (
	maxPhotoSizeBytes = 10 << 20
	maxSVGSizeBytes   = 1 << 20
	maxImageDimension = 8192
	maxImagePixels    = 24_000_000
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
	if len(data) == 0 || len(data) > maxPhotoSizeBytes {
		return "", "", fmt.Errorf("ukuran file gambar tidak valid")
	}
	if extension == ".svg" {
		if len(data) > maxSVGSizeBytes {
			return "", "", fmt.Errorf("ukuran SVG melebihi 1 MiB")
		}
		if err := validateSafeSVG(data); err != nil {
			return "", "", err
		}
		return extension, contentType, nil
	}

	// Periksa ukuran sebelum decoder mengalokasikan buffer untuk piksel.
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || "image/"+format != contentType || !safeImageSize(config.Width, config.Height) {
		return "", "", fmt.Errorf("format atau dimensi gambar tidak valid")
	}
	if format == "gif" {
		if !safeGIFFrames(data) {
			return "", "", fmt.Errorf("frame GIF tidak valid atau terlalu besar")
		}
		// Setelah anggaran piksel diperiksa, validasi seluruh frame termasuk animasi.
		if _, err := gif.DecodeAll(bytes.NewReader(data)); err != nil {
			return "", "", fmt.Errorf("isi GIF tidak valid: %w", err)
		}
	} else if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return "", "", fmt.Errorf("isi gambar tidak valid: %w", err)
	}
	return extension, contentType, nil
}

func safeImageSize(width, height int) bool {
	return width > 0 && height > 0 && width <= maxImageDimension &&
		height <= maxImageDimension && int64(width)*int64(height) <= maxImagePixels
}

// safeGIFFrames menghitung piksel sebelum DecodeAll menyimpan semua frame ke memori.
func safeGIFFrames(data []byte) bool {
	if len(data) < 13 {
		return false
	}
	framePixels, frames := 0, 0
	offset := 13 + gifColorTableSize(data[10])
	for offset < len(data) {
		switch data[offset] {
		case 0x3b: // Penutup GIF.
			return frames > 0 && offset+1 == len(data)
		case 0x21: // Label ekstensi diikuti rangkaian subblok.
			offset += 2
		case 0x2c: // Deskriptor frame diikuti tabel warna dan data terkompresi.
			if len(data)-offset < 10 {
				return false
			}
			width := int(binary.LittleEndian.Uint16(data[offset+5:]))
			height := int(binary.LittleEndian.Uint16(data[offset+7:]))
			if !safeImageSize(width, height) {
				return false
			}
			framePixels += width * height
			frames++
			if framePixels > maxImagePixels || frames > 256 {
				return false
			}
			offset += 11 + gifColorTableSize(data[offset+9])
		default:
			return false
		}
		// Lewati setiap subblok tanpa mendekompresi isinya.
		for {
			if offset >= len(data) {
				return false
			}
			size := int(data[offset])
			offset += 1 + size
			if size == 0 {
				break
			}
		}
	}
	return false
}

func gifColorTableSize(flags byte) int {
	if flags&0x80 == 0 {
		return 0
	}
	return 3 * (2 << (flags & 7))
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
				if attribute.Name.Local == "viewBox" && !safeSVGViewBox(attribute.Value) {
					return fmt.Errorf("viewBox SVG tidak valid")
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
	return err == nil && dimension > 0 && dimension*factor <= maxImageDimension
}

// containsUnsafeSVGValue Mendeteksi nilai SVG yang dapat memuat konten berbahaya.
func containsUnsafeSVGValue(value string) bool {
	// Backslash dapat mengubah arti nilai presentasi melalui escape CSS.
	if strings.Contains(value, "\\") {
		return true
	}
	lower := strings.ToLower(value)
	for _, marker := range []string{"javascript:", "data:", "http:", "https:", "file:", "url(", "expression", "@import"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// safeSVGViewBox membatasi area gambar dan menolak nilai tak berhingga.
func safeSVGViewBox(value string) bool {
	parts := strings.Fields(strings.ReplaceAll(value, ",", " "))
	if len(parts) != 4 {
		return false
	}
	var dimensions [2]float64
	for index, part := range parts {
		number, err := strconv.ParseFloat(part, 64)
		if err != nil || !(number >= -maxImageDimension && number <= maxImageDimension) {
			return false
		}
		if index >= 2 {
			dimensions[index-2] = number
		}
	}
	return dimensions[0] > 0 && dimensions[1] > 0 && dimensions[0]*dimensions[1] <= maxImagePixels
}
