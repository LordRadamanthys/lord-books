package devices

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

type xtpgCopy struct {
	seq        uint32
	chapter    uint16
	start, end uint32
	percent    byte
}

func buildXTPG(path string, copies ...xtpgCopy) []byte {
	le := binary.LittleEndian
	var out []byte
	for _, c := range copies {
		var p []byte
		str := func(s string) { p = append(le.AppendUint16(p, uint16(len(s))), s...) }
		p = le.AppendUint16(p, 3)
		str("e2_0011223344556677")
		p = le.AppendUint16(p, 1)
		str("/sdcard/" + path)
		for _, off := range []uint32{c.start, c.end} {
			p = le.AppendUint32(p, off)
			p = le.AppendUint16(p, 0)
			p = le.AppendUint16(p, c.chapter)
		}
		p = le.AppendUint32(p, 16) // page
		p = le.AppendUint32(p, 0)
		p = append(p, c.percent)
		p = append(p, make([]byte, 8+13)...)
		str("Ficção")
		str("Ana Silva")

		h := make([]byte, 64)
		copy(h, "XTPG")
		le.PutUint16(h[4:], 1)
		le.PutUint16(h[6:], 64)
		le.PutUint32(h[12:], 1)
		le.PutUint32(h[16:], uint32(len(p)))
		le.PutUint32(h[24:], crc32.ChecksumIEEE(p))
		le.PutUint32(h[28:], c.seq)
		le.PutUint32(h[20:], crc32.ChecksumIEEE(h))
		slot := make([]byte, 512)
		copy(slot, append(h, p...))
		out = append(out, slot...)
	}
	return out
}

func TestParseXTPG(t *testing.T) {
	old := xtpgCopy{seq: 19, chapter: 6, start: 10, end: 20, percent: 3}
	cur := xtpgCopy{seq: 20, chapter: 7, start: 13392, end: 14013, percent: 4}
	for name, data := range map[string][]byte{
		"latest second": buildXTPG("a/b.epub", old, cur),
		"latest first":  buildXTPG("a/b.epub", cur, old),
	} {
		p, ok := parseXTPG(data)
		if !ok || p.Chapter != 7 || p.Start != 13392 || p.End != 14013 || p.Percent != 4 ||
			p.Path != "a/b.epub" || p.Title != "Ficção" || p.Author != "Ana Silva" {
			t.Errorf("%s: %+v %v", name, p, ok)
		}
	}

	// Power lost while writing the newest copy: the previous one is used.
	torn := buildXTPG("a/b.epub", old, cur)
	torn[512+100] ^= 0xff
	if p, ok := parseXTPG(torn); !ok || p.Chapter != 6 {
		t.Errorf("torn write: %+v %v, want the older copy", p, ok)
	}

	good := buildXTPG("a/b.epub", cur)
	for n := range good {
		parseXTPG(good[:n]) // truncated files must not panic
	}
	for name, data := range map[string][]byte{"empty": nil, "zeros": make([]byte, 1024), "noise": bytes.Repeat([]byte("XTPG\x01\x00\x40\x00\xff\xff"), 200)} {
		if _, ok := parseXTPG(data); ok {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestReadProgress(t *testing.T) {
	mount := t.TempDir()
	dir := filepath.Join(mount, xteinkBooks, "e2_0011223344556677")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "progress.xtpg"), buildXTPG("x.epub", xtpgCopy{seq: 1, percent: 9}), 0o644)
	os.MkdirAll(filepath.Join(mount, xteinkBooks, "e2_vazio"), 0o755)

	d := Device{Mount: mount, Profile: Profiles[Xteink]}
	got, err := ReadProgress(d)
	if err != nil || len(got) != 1 || got[0].Percent != 9 || got[0].ReadAt.IsZero() {
		t.Errorf("got %+v, %v", got, err)
	}
	if got, err := ReadProgress(Device{Mount: t.TempDir(), Profile: Profiles[Xteink]}); err != nil || len(got) != 0 {
		t.Errorf("card without progress: %+v, %v", got, err)
	}
	d.Profile = Profiles[Kobo]
	if got, _ := ReadProgress(d); len(got) != 0 {
		t.Error("read Xteink progress from a Kobo")
	}
}
