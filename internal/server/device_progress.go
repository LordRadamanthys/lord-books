package server

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/LordRadamanthys/lord-books/internal/db"
	"github.com/LordRadamanthys/lord-books/internal/devices"
	"github.com/LordRadamanthys/lord-books/internal/epub"
)

var progressMu sync.Mutex // one import at a time, so two tabs can't interleave

// readDeviceProgress brings the reading positions stored on a connected device into the
// library. Nothing is written to the device, and repeating it changes nothing.
func (s *server) readDeviceProgress(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Device string `json:"device"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad json", 400)
		return
	}
	dev, err := devices.Find(r.Context(), req.Device)
	if err != nil {
		http.Error(w, err.Error(), 404)
		return
	}
	positions, err := devices.ReadProgress(dev)
	if err != nil {
		http.Error(w, "não foi possível ler o progresso do dispositivo: "+err.Error(), 500)
		return
	}
	updated, err := s.applyDeviceProgress(r.Context(), dev, positions)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"found": len(positions), "updated": updated})
}

type progressUpdate struct {
	BookID  int     `json:"book_id"`
	Title   string  `json:"title"`
	Percent float64 `json:"percent"`
}

func (s *server) applyDeviceProgress(ctx context.Context, dev devices.Device, positions []devices.Progress) ([]progressUpdate, error) {
	progressMu.Lock()
	defer progressMu.Unlock()
	updated := []progressUpdate{}
	var library []db.Book
	for _, p := range positions {
		if p.Percent == 0 {
			continue // only opened; must not reset progress made elsewhere
		}
		doc, mark := "usb:"+p.ID, fmt.Sprintf("%d:%d", p.Chapter, p.Start)
		prev, err := s.db.GetSyncPosition(ctx, doc)
		if err != nil {
			return nil, err
		}
		if prev != nil && prev.BookID != 0 && prev.Progress == mark {
			continue
		}
		if library == nil {
			if library, _, err = s.db.ListBooks(ctx, db.ListFilter{}); err != nil {
				return nil, err
			}
		}
		book := findDeviceBook(dev, p, library)
		if book == nil {
			continue
		}
		readAt := p.ReadAt.UTC().Truncate(time.Second)
		if now := time.Now().UTC(); readAt.After(now) {
			readAt = now // the reader's clock is ahead
		}
		// The most recent reading wins, whether it happened here or on the device.
		if cur, err := s.db.GetProgress(ctx, book.ID); err != nil {
			return nil, err
		} else if cur != nil {
			if t, err := time.Parse(time.DateTime, cur.Updated); err == nil && t.After(readAt) {
				continue
			}
		}
		local := devicePosition(book, p)
		err = s.db.SaveSyncPosition(ctx, db.SyncPosition{
			Document: doc, BookID: book.ID, Progress: mark, Percentage: local.Percent / 100,
			Device: dev.Label, Title: book.Title, Timestamp: readAt.Unix(),
		}, local)
		if err != nil {
			return nil, err
		}
		updated = append(updated, progressUpdate{book.ID, book.Title, local.Percent})
	}
	return updated, nil
}

// findDeviceBook finds the library book a position belongs to: same title and author,
// preferring the copy of the same size, or else identical content.
func findDeviceBook(dev devices.Device, p devices.Progress, library []db.Book) *db.Book {
	file, fileErr := devices.OpenBook(dev, p.Path)
	keys := map[string]bool{}
	if p.Author != "" {
		for _, k := range devices.MatchKeys(p.Title, []string{p.Author}) {
			keys[k] = true
		}
	}
	var named []*db.Book
	for i := range library {
		b := &library[i]
		for _, k := range devices.MatchKeys(b.Title, b.Authors) {
			if keys[k] {
				if fileErr == nil && b.FileSize == file.Size {
					return b
				}
				named = append(named, b)
				break
			}
		}
	}
	if len(named) == 1 {
		return named[0]
	}
	if fileErr != nil {
		return nil
	}
	// Hashing reads the whole file over slow USB, so only a same-size book is worth it.
	for i := range library {
		if b := &library[i]; b.FileSize == file.Size && b.FileHash != "" && file.Hash() == b.FileHash {
			return b
		}
	}
	return nil
}

// devicePosition converts a device position to one for the app's reader. Both count the
// bytes of each chapter's file, so the place is nearly exact. If the result disagrees
// with the percentage the device shows, the files differ and only that percentage is used.
func devicePosition(b *db.Book, p devices.Progress) db.Progress {
	if b.Format == "epub" {
		if st, err := epub.ReadStructure(b.FilePath); err == nil && p.Chapter < len(st.Spine) {
			var before, total float64
			for i, it := range st.Spine {
				if i < p.Chapter {
					before += float64(it.Size)
				}
				total += float64(it.Size)
			}
			size := float64(st.Spine[p.Chapter].Size)
			percent := (before + min(size, float64(p.End))) / total * 100
			if size > 0 && math.Abs(percent-float64(p.Percent)) <= 2 {
				return db.Progress{Spine: p.Chapter, Fraction: min(1, float64(p.Start)/size), Percent: percent}
			}
			return positionAt(st, float64(p.Percent))
		}
	}
	return db.Progress{Percent: float64(p.Percent)}
}

func positionAt(st *epub.Structure, percent float64) db.Progress {
	var total float64
	for _, it := range st.Spine {
		total += float64(it.Size)
	}
	pos := db.Progress{Percent: percent}
	left := total * percent / 100
	for i, it := range st.Spine {
		size := float64(it.Size)
		if left <= size || i == len(st.Spine)-1 {
			pos.Spine = i
			if size > 0 {
				pos.Fraction = min(1, left/size)
			}
			break
		}
		left -= size
	}
	return pos
}
