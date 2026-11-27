package xlsx

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestWrite(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, "RSVP", [][]string{{"Nama", "Status", "Jumlah"}, {"Andi & Keluarga", "Hadir", "2"}, {"Nomor", "0812", "x"}}); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == "xl/worksheets/sheet1.xml" {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			s := string(b)
			if !strings.Contains(s, "Andi &amp; Keluarga") || !strings.Contains(s, "<v>2</v>") || !strings.Contains(s, ">0812<") {
				t.Fatal(s)
			}
			return
		}
	}
	t.Fatal("sheet tidak ada")
}
