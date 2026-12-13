package devices

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Progress is where a book was left on a device, read from the device's own files.
type Progress struct {
	ID      string // the firmware's id for the book
	Path    string // relative to the volume root, "/"-separated
	Title   string
	Author  string
	Chapter int   // index in the EPUB spine
	Start   int64 // byte offsets of the page in the chapter's file
	End     int64
	Percent int // whole percent, rounded down by the device
	ReadAt  time.Time
}

// Xteink's firmware keeps one folder per book here, with the position in progress.xtpg.
const xteinkBooks = "XTData/reading/books"

const maxProgressBooks = 5000

// ReadProgress returns the reading positions stored on an Xteink card. It only reads.
// Other devices, and cards without these files, give an empty list.
func ReadProgress(d Device) ([]Progress, error) {
	if d.Kind != Xteink {
		return nil, nil
	}
	root, err := Destination(d, xteinkBooks)
	if err != nil {
		return nil, err
	}
	dirs, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(dirs) > maxProgressBooks {
		dirs = dirs[:maxProgressBooks]
	}
	var out []Progress
	for _, e := range dirs {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		file := filepath.Join(root, e.Name(), "progress.xtpg")
		st, err := os.Lstat(file)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		f, err := os.Open(file)
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, 64<<10))
		f.Close()
		if err != nil {
			continue
		}
		if p, ok := parseXTPG(data); ok {
			p.ReadAt = st.ModTime()
			out = append(out, p)
		}
	}
	return out, nil
}

// parseXTPG decodes progress.xtpg, worked out from a card written by the Licorice
// firmware. The file holds two copies, at 0 and at 512 bytes (more for long names), which
// the device overwrites in turns; the valid one with the highest counter is the latest.
//
// Copy: "XTPG", u16 version, u16 header size (64), 8 bytes, u32 payload size,
// u32 CRC of the header with this field zeroed, u32 CRC of the payload, u32 counter.
// Payload: u16 version, id, u16 type, path, then the page start and end, each as u32
// offset + u16 + u16 chapter, u32 page, u32, u8 percent, u64, 13 bytes, title, author.
// Strings have a u16 length; everything is little-endian.
func parseXTPG(data []byte) (Progress, bool) {
	le := binary.LittleEndian
	var best Progress
	var bestSeq uint32
	found := false
	for off := 0; off+64 <= len(data); off += 512 {
		b := data[off:]
		if !bytes.HasPrefix(b, []byte("XTPG")) || le.Uint16(b[4:]) != 1 || le.Uint16(b[6:]) != 64 {
			continue
		}
		size := int64(le.Uint32(b[16:]))
		if size > int64(len(b)-64) {
			continue
		}
		header := bytes.Clone(b[:64])
		clear(header[20:24])
		payload := b[64 : 64+size]
		if crc32.ChecksumIEEE(header) != le.Uint32(b[20:]) || crc32.ChecksumIEEE(payload) != le.Uint32(b[24:]) {
			continue
		}
		seq := le.Uint32(b[28:])
		if found && seq <= bestSeq {
			continue
		}
		if p, ok := parseXTPGPayload(payload); ok {
			best, bestSeq, found = p, seq, true
		}
	}
	return best, found
}

func parseXTPGPayload(b []byte) (Progress, bool) {
	le := binary.LittleEndian
	ok := true
	take := func(n int) []byte {
		if !ok || len(b) < n {
			ok = false
			return make([]byte, n)
		}
		v := b[:n]
		b = b[n:]
		return v
	}
	str := func() string { return string(take(int(le.Uint16(take(2))))) }

	if le.Uint16(take(2)) != 3 {
		return Progress{}, false // a layout we have not seen: better nothing than a wrong position
	}
	var p Progress
	p.ID = str()
	take(2)
	path, onCard := strings.CutPrefix(str(), "/sdcard/")
	p.Path = path
	start, end := take(8), take(8)
	p.Start, p.Chapter = int64(le.Uint32(start)), int(le.Uint16(start[6:]))
	p.End = int64(le.Uint32(end))
	if le.Uint16(end[6:]) != le.Uint16(start[6:]) || p.End < p.Start {
		p.End = p.Start // the page runs into the next chapter
	}
	take(8)
	p.Percent = int(take(1)[0])
	if !ok || !onCard || p.ID == "" || p.Percent > 100 {
		return Progress{}, false
	}
	take(8 + 13)
	p.Title, p.Author = str(), str()
	return p, true
}

// OpenBook describes a single e-book file on the device, without reading its contents.
func OpenBook(d Device, rel string) (DeviceBook, error) {
	abs, err := BookFile(d, rel)
	if err != nil {
		return DeviceBook{}, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return DeviceBook{}, err
	}
	format := bookExts[strings.ToLower(filepath.Ext(abs))]
	return DeviceBook{Path: rel, Format: format, Size: st.Size(), abs: abs, mod: st.ModTime()}, nil
}
