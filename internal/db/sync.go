package db

import (
	"context"
	"database/sql"
	"errors"
)

// SyncPosition is a reading position as KOReader-compatible readers exchange it.
// Progress is opaque to us (an XPointer for EPUBs, a page number for PDFs).
type SyncPosition struct {
	Document   string
	BookID     int // 0 when the document is not a book of this library
	Progress   string
	Percentage float64 // 0 to 1
	Device     string
	DeviceID   string
	Title      string // sent by the reader; only used to name unknown documents
	Timestamp  int64
}

// GetSyncPosition returns nil when nothing was synced for the document.
func (d *DB) GetSyncPosition(ctx context.Context, document string) (*SyncPosition, error) {
	return scanSync(d.conn.QueryRowContext(ctx, syncCols+` WHERE document = ?`, document))
}

// LastSync returns the most recent position received over Wi-Fi, or nil. Positions read
// from a connected device ("usb:" documents) are not included.
func (d *DB) LastSync(ctx context.Context) (*SyncPosition, error) {
	return scanSync(d.conn.QueryRowContext(ctx, syncCols+` WHERE document NOT LIKE 'usb:%' ORDER BY timestamp DESC, rowid DESC LIMIT 1`))
}

const syncCols = `SELECT document, COALESCE(book_id, 0), progress, percentage, device, device_id, title, timestamp FROM sync_progress`

func scanSync(row *sql.Row) (*SyncPosition, error) {
	var p SyncPosition
	err := row.Scan(&p.Document, &p.BookID, &p.Progress, &p.Percentage, &p.Device, &p.DeviceID, &p.Title, &p.Timestamp)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// SaveSyncPosition stores what a reader sent. When the document is a library book, local
// also becomes the book's progress, and the book moves from "want" to "reading" and, at
// the end, to "read". A book already marked as read stays that way when reopened.
func (d *DB) SaveSyncPosition(ctx context.Context, p SyncPosition, local Progress) error {
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var bookID any
	if p.BookID > 0 {
		bookID = p.BookID
	}
	// INSERT OR REPLACE gives the row a new rowid, so LastSync can break ties.
	if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO sync_progress
		(document, book_id, progress, percentage, device, device_id, title, timestamp) VALUES(?,?,?,?,?,?,?,?)`,
		p.Document, bookID, p.Progress, p.Percentage, p.Device, p.DeviceID, p.Title, p.Timestamp); err != nil {
		return err
	}
	if p.BookID > 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO reading_progress(book_id, spine, fraction, percent, updated)
			VALUES(?, ?, ?, ?, datetime(?, 'unixepoch'))
			ON CONFLICT(book_id) DO UPDATE SET spine = excluded.spine, fraction = excluded.fraction,
				percent = excluded.percent, updated = excluded.updated`,
			p.BookID, local.Spine, local.Fraction, local.Percent, p.Timestamp); err != nil {
			return err
		}
		status, from := "", ""
		switch {
		case local.Percent >= 99:
			status, from = "read", "('want','reading')"
		case local.Percent > 0:
			status, from = "reading", "('want')"
		}
		if status != "" {
			if _, err := tx.ExecContext(ctx, `UPDATE books SET read_status = ? WHERE id = ? AND read_status IN `+from, status, p.BookID); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// BooksWithoutDigest lists the files whose KOReader digest was not computed yet.
func (d *DB) BooksWithoutDigest(ctx context.Context) (map[int]string, error) {
	rows, err := d.conn.QueryContext(ctx, `SELECT id, file_path FROM books
		WHERE file_path != '' AND id NOT IN (SELECT book_id FROM book_digests)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]string{}
	for rows.Next() {
		var id int
		var path string
		if err := rows.Scan(&id, &path); err != nil {
			return nil, err
		}
		out[id] = path
	}
	return out, rows.Err()
}

func (d *DB) SaveDigest(ctx context.Context, bookID int, digest string) error {
	_, err := d.conn.ExecContext(ctx, `INSERT OR REPLACE INTO book_digests(book_id, digest) VALUES(?, ?)`, bookID, digest)
	return err
}

// BookByDigest returns 0 when no library file has that digest.
func (d *DB) BookByDigest(ctx context.Context, digest string) (int, error) {
	var id int
	err := d.conn.QueryRowContext(ctx, `SELECT book_id FROM book_digests WHERE digest = ? LIMIT 1`, digest).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}
