package kosync

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/LordRadamanthys/lord-books/internal/db"
	"github.com/LordRadamanthys/lord-books/internal/devices"
	"github.com/LordRadamanthys/lord-books/internal/epub"
	"github.com/LordRadamanthys/lord-books/internal/opds"
)

// PartialMD5 is KOReader's document id: the MD5 of 1 KB samples at 0, 1 KB, 4 KB,
// 16 KB... up to 1 GB, so large files stay cheap to identify.
func PartialMD5(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	buf := make([]byte, 1024)
	for i := -1; i <= 10; i++ {
		// KOReader's shift by -2 overflows to 0 on its 32-bit integers.
		var off int64
		if i >= 0 {
			off = 1024 << (2 * i)
		}
		n, err := f.ReadAt(buf, off)
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		if n == 0 {
			break
		}
		h.Write(buf[:n])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// metadata is optional; readers only send it when the user allows it.
type metadata struct {
	Filename string `json:"filename"`
	Title    string `json:"title"`
	Authors  string `json:"authors"`
}

// findBook maps a document id to a library book, or 0. Readers identify a file by its
// content or by its name, so both are tried, then the metadata if it came along.
func (s *Server) findBook(ctx context.Context, document string, meta metadata) (int, error) {
	missing, err := s.store.BooksWithoutDigest(ctx)
	if err != nil {
		return 0, err
	}
	for id, file := range missing {
		digest, err := PartialMD5(file)
		if err != nil {
			log.Printf("kosync: %v", err)
			continue
		}
		if err := s.store.SaveDigest(ctx, id, digest); err != nil {
			return 0, err
		}
	}
	if id, err := s.store.BookByDigest(ctx, document); id != 0 || err != nil {
		return id, err
	}

	books, _, err := s.store.ListBooks(ctx, db.ListFilter{})
	if err != nil {
		return 0, err
	}
	// An ambiguous name (two editions with the same title) must not update the wrong book.
	unique := func(match func(db.Book) bool) int {
		found := 0
		for _, b := range books {
			if match(b) {
				if found != 0 {
					return 0
				}
				found = b.ID
			}
		}
		return found
	}
	if id := unique(func(b db.Book) bool {
		for _, name := range fileNames(b) {
			if md5Hex(name) == document {
				return true
			}
		}
		return false
	}); id != 0 {
		return id, nil
	}
	if name := path.Base(meta.Filename); meta.Filename != "" {
		if id := unique(func(b db.Book) bool {
			for _, n := range fileNames(b) {
				if strings.EqualFold(n, name) {
					return true
				}
			}
			return false
		}); id != 0 {
			return id, nil
		}
	}
	if meta.Title == "" || meta.Authors == "" {
		return 0, nil
	}
	return unique(func(b db.Book) bool {
		if !strings.EqualFold(strings.TrimSpace(b.Title), strings.TrimSpace(meta.Title)) {
			return false
		}
		for _, a := range b.Authors {
			if strings.Contains(strings.ToLower(meta.Authors), strings.ToLower(a)) {
				return true
			}
		}
		return false
	}), nil
}

// fileNames lists the names a book's file gets on each way to a reader.
func fileNames(b db.Book) []string {
	return []string{
		filepath.Base(b.FilePath),
		devices.FileName(b.Title, strings.Join(b.Authors, ", "), b.Format),
		opds.FileName(b.Title, b.Format),
	}
}

var docFragment = regexp.MustCompile(`^/body/DocFragment(?:\[(\d+)\])?`)

// localPosition turns a reader's position into one for the app's own reader. EPUB
// XPointers name the spine document (DocFragment, counted from 1); how far into it comes
// from the overall percentage, so it lands close to the place, not exactly on it.
func localPosition(b *db.Book, progress string, percentage float64) db.Progress {
	p := db.Progress{Percent: percentage * 100}
	if b.Format != "epub" {
		return p
	}
	st, err := epub.ReadStructure(b.FilePath)
	if err != nil || len(st.Spine) == 0 {
		return p
	}
	var total float64
	before := make([]float64, len(st.Spine))
	for i, it := range st.Spine {
		before[i] = total
		total += float64(it.Size)
	}
	target := percentage * total
	p.Spine = -1
	if m := docFragment.FindStringSubmatch(progress); m != nil {
		n := 1
		if m[1] != "" {
			n, _ = strconv.Atoi(m[1])
		}
		if n >= 1 && n <= len(st.Spine) {
			p.Spine = n - 1
		}
	}
	if p.Spine < 0 {
		p.Spine = 0
		for i := range st.Spine {
			if before[i] <= target {
				p.Spine = i
			}
		}
	}
	if size := float64(st.Spine[p.Spine].Size); size > 0 {
		p.Fraction = min(1, max(0, (target-before[p.Spine])/size))
	}
	return p
}
