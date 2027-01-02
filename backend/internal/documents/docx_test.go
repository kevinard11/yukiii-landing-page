package documents

import "testing"

func TestTemplate(t *testing.T) {
	if !Valid(invitation) || Valid([]byte("bukan docx")) {
		t.Fatal("validasi paket")
	}
	for _, s := range []string{`<Relationship TargetMode="External" Target="file:///tmp/a"/>`, `<instrText/>`, `<Override ContentType="macroEnabled"/>`} {
		if validXML("part.xml", []byte(s)) {
			t.Fatal("konten aktif lolos")
		}
	}
}
