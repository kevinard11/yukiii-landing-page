package documents

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/xml"
	"io"
	"net/url"
	"path"
	"strings"
)

//go:embed undangan.docx
var invitation []byte

const MaxSize = 5 << 20

// Batasi total data aktual, bukan hanya ukuran yang diiklankan direktori ZIP.
func Valid(data []byte) bool {
	if len(data) > MaxSize {
		return false
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 300 {
		return false
	}
	left := int64(20 << 20)
	seen := map[string]bool{}
	for _, f := range z.File {
		name := strings.ToLower(f.Name)
		if f.FileInfo().IsDir() {
			continue
		}
		if seen[name] || strings.ContainsAny(name, "\\:") || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "../") || path.Clean(name) != name || f.UncompressedSize64 > uint64(left) {
			return false
		}
		seen[name] = true
		switch path.Ext(name) {
		case ".rels", ".xml", ".jpg", ".jpeg", ".png", ".gif":
		default:
			return false
		}
		r, e := f.Open()
		if e != nil {
			return false
		}
		b, e := io.ReadAll(io.LimitReader(r, left+1))
		r.Close()
		left -= int64(len(b))
		if e != nil || left < 0 {
			return false
		}
		switch path.Ext(name) {
		case ".xml", ".rels":
			if !validXML(name, b) {
				return false
			}
		case ".png":
			if !bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")) {
				return false
			}
		case ".gif":
			if !bytes.HasPrefix(b, []byte("GIF8")) {
				return false
			}
		default:
			if !bytes.HasPrefix(b, []byte{255, 216, 255}) {
				return false
			}
		}
	}
	return seen["word/document.xml"] && seen["[content_types].xml"] && seen["_rels/.rels"]
}
func validXML(name string, b []byte) bool {
	d := xml.NewDecoder(bytes.NewReader(b))
	depth := 0
	root := false
	body := false
	for {
		token, err := d.Token()
		if err == io.EOF {
			return root && (name != "word/document.xml" || body)
		}
		if err != nil {
			return false
		}
		switch tag := token.(type) {
		case xml.Directive:
			return false
		case xml.EndElement:
			depth--
		case xml.StartElement:
			depth++
			if depth > 100 {
				return false
			}
			if depth == 1 {
				if root || name == "word/document.xml" && tag.Name.Local != "document" {
					return false
				}
				root = true
			}
			switch tag.Name.Local {
			case "body":
				body = true
			case "altChunk", "object", "OLEObject", "instrText", "fldSimple", "control", "subDoc":
				return false
			}
			var target, kind string
			external := false
			for _, a := range tag.Attr {
				v := strings.ToLower(a.Value)
				switch a.Name.Local {
				case "TargetMode":
					external = v == "external"
				case "Target":
					target = v
				case "Type", "ContentType":
					kind = v
					if strings.Contains(v, "macroenabled") || strings.Contains(v, "vbaproject") || strings.Contains(v, "oleobject") {
						return false
					}
				}
			}
			if tag.Name.Local == "Relationship" && (external || strings.Contains(target, ":") || strings.HasPrefix(target, "//")) {
				u, e := url.Parse(target)
				if !external || !strings.HasSuffix(kind, "/hyperlink") || e != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
					return false
				}
			}
		}
	}
}
