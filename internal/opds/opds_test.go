package opds

import (
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LordRadamanthys/lord-books/internal/db"
)

func TestCatalogLanguage(t *testing.T) {
	store, err := db.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.InsertBook(context.Background(), db.InsertBook{Title: "X", Authors: []string{"Desconhecido"},
		Tags: []string{"a"}, FilePath: "x", Format: "epub", FileHash: "x"}); err != nil {
		t.Fatal(err)
	}
	lang := "pt"
	h := New(store, func(pt, en string) string {
		if lang == "en" {
			return en
		}
		return pt
	}).handler()
	get := func(path string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatalf("%s: status %d", path, w.Code)
		}
		return w.Body.String()
	}
	for _, c := range []struct{ path, pt, en string }{
		{"/opds", "Livros agrupados por autor", "Books grouped by author"},
		{"/opds", "Livros: 1, ", "Books: 1, "},
		{"/opds/authors", "Desconhecido", "Unknown"},
		{"/opds/tags", "Livros: 1", "Books: 1"},
		{"/opds/books?sort=title", "Por título", "By title"},
		{"/opds/search?q=x", "Busca: x", "Search: x"},
		{"/opds/search.xml", "Buscar livros", "Search books"},
	} {
		lang = "pt"
		if body := get(c.path); !strings.Contains(body, c.pt) {
			t.Errorf("%s em português: falta %q", c.path, c.pt)
		}
		lang = "en"
		if body := get(c.path); !strings.Contains(body, c.en) || strings.Contains(body, c.pt) {
			t.Errorf("%s in English: want %q without %q", c.path, c.en, c.pt)
		}
	}
}
