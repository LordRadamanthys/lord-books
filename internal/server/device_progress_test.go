package server

import (
	"archive/zip"
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LordRadamanthys/lord-books/internal/db"
	"github.com/LordRadamanthys/lord-books/internal/devices"
)

func TestApplyDeviceProgress(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	s := &server{db: store}

	file := filepath.Join(dir, "l.epub")
	f, _ := os.Create(file)
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"c.opf": `<package xmlns="http://www.idpf.org/2007/opf"><metadata/><manifest>
			<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest>
			<spine><itemref idref="a"/><itemref idref="b"/></spine></package>`,
		"a.xhtml": strings.Repeat("a", 5000), "b.xhtml": strings.Repeat("b", 5000),
	} {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	id, err := store.InsertBook(ctx, db.InsertBook{Title: "Ficção", Authors: []string{"Ana Silva"}, FilePath: file, Format: "epub", FileHash: "x", FileSize: 1})
	if err != nil {
		t.Fatal(err)
	}

	dev := devices.Device{Mount: t.TempDir(), Profile: devices.Profiles[devices.Xteink]}
	read := time.Now().Add(-time.Hour)
	apply := func(p devices.Progress) int {
		t.Helper()
		p.ID, p.Path, p.Title, p.Author = "e2_1", "l.epub", "Ficcao", "Ana Silva"
		up, err := s.applyDeviceProgress(ctx, dev, []devices.Progress{p})
		if err != nil {
			t.Fatal(err)
		}
		return len(up)
	}

	if apply(devices.Progress{Percent: 0, ReadAt: read}) != 0 {
		t.Error("a book that was only opened changed the library")
	}
	half := devices.Progress{Chapter: 1, Start: 2400, End: 2500, Percent: 75, ReadAt: read}
	if apply(half) != 1 {
		t.Fatal("position was not applied")
	}
	b, _ := store.GetBook(ctx, id)
	p, _ := store.GetProgress(ctx, id)
	if b.ReadStatus != "reading" || b.Progress != 75 || p.Spine != 1 || math.Abs(p.Fraction-0.48) > 0.001 {
		t.Errorf("book %v%% %s, position %+v", b.Progress, b.ReadStatus, p)
	}
	if apply(half) != 0 {
		t.Error("the same position was applied twice")
	}

	// Reading on in the app makes the card's position old, until the device is used again.
	store.SaveProgress(ctx, id, db.Progress{Spine: 1, Fraction: 0.9, Percent: 95})
	if apply(devices.Progress{Chapter: 1, Start: 3000, End: 3100, Percent: 81, ReadAt: read}) != 0 {
		t.Error("an older position replaced a newer one")
	}
	if apply(devices.Progress{Chapter: 1, Start: 4900, End: 5000, Percent: 100, ReadAt: time.Now().Add(time.Minute)}) != 1 {
		t.Error("a newer position was ignored")
	}
	if b, _ = store.GetBook(ctx, id); b.ReadStatus != "read" {
		t.Errorf("finished book is %q", b.ReadStatus)
	}

	// A different edition: chapter and percentage disagree, so the percentage decides.
	if got := devicePosition(b, devices.Progress{Chapter: 0, Start: 10, End: 20, Percent: 75}); got.Percent != 75 || got.Spine != 1 || got.Fraction != 0.5 {
		t.Errorf("mismatched file: %+v", got)
	}
	if last, _ := store.LastSync(ctx); last != nil {
		t.Error("a USB position shows up as a Wi-Fi sync")
	}
}
