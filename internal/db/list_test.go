package db

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

func TestListBooksByTags(t *testing.T) {
	ctx := context.Background()
	d, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	tag := map[string]int{}
	for i, tags := range [][]string{{"epic", "dragons"}, {"epic"}, {"dragons"}, nil} {
		res, err := d.conn.Exec(`INSERT INTO books(title, file_path, file_hash, format) VALUES(?, ?, ?, 'epub')`,
			fmt.Sprintf("Book %d", i+1), fmt.Sprintf("f%d", i), fmt.Sprintf("h%d", i))
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		for _, n := range tags {
			if tag[n], err = d.GetOrCreateTag(ctx, n); err != nil {
				t.Fatal(err)
			}
			if err := d.AddBookTag(ctx, int(id), tag[n]); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, c := range []struct {
		f    ListFilter
		want string
	}{
		{ListFilter{}, "Book 1,Book 2,Book 3,Book 4,"},
		{ListFilter{TagIDs: []int{tag["epic"]}}, "Book 1,Book 2,"},
		{ListFilter{TagIDs: []int{tag["epic"], tag["dragons"]}}, "Book 1,"},
		{ListFilter{TagIDs: []int{tag["dragons"]}, Query: "book 3"}, "Book 3,"},
		{ListFilter{TagIDs: []int{tag["epic"]}, ReadStatus: "read"}, ""},
	} {
		c.f.Sort = "title"
		books, total, err := d.ListBooks(ctx, c.f)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		for _, b := range books {
			got += b.Title + ","
		}
		if got != c.want || total != len(books) {
			t.Errorf("%+v: got %q (total %d), want %q", c.f, got, total, c.want)
		}
	}
}
