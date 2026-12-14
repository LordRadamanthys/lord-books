package kosync

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LordRadamanthys/lord-books/internal/db"
)

func setup(t *testing.T) (*db.DB, *httptest.Server, int, string) {
	t.Helper()
	dir := t.TempDir()
	store, err := db.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })

	file := filepath.Join(dir, "Livro Teste.epub")
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	add := func(name, body string) {
		w, _ := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		w.Write([]byte(body))
	}
	add("META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="c.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)
	add("c.opf", `<package xmlns="http://www.idpf.org/2007/opf"><metadata/><manifest>
		<item id="a" href="a.xhtml" media-type="application/xhtml+xml"/><item id="b" href="b.xhtml" media-type="application/xhtml+xml"/></manifest>
		<spine><itemref idref="a"/><itemref idref="b"/></spine></package>`)
	add("a.xhtml", strings.Repeat("a", 5000))
	add("b.xhtml", strings.Repeat("b", 5000))
	z.Close()
	os.WriteFile(file, buf.Bytes(), 0o644)

	id, err := store.InsertBook(context.Background(), db.InsertBook{Title: "Livro: Teste", Authors: []string{"Ana Silva"}, FilePath: file, Format: "epub", FileHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	s := New(store, func(pt, en string) string { return pt })
	s.account = Account{User: "leitor", Key: KeyFor("segredo")}
	srv := httptest.NewServer(s.handler())
	t.Cleanup(srv.Close)
	return store, srv, id, file
}

func call(t *testing.T, srv *httptest.Server, method, path, key string, body any) (int, map[string]any) {
	t.Helper()
	var raw bytes.Buffer
	if body != nil {
		json.NewEncoder(&raw).Encode(body)
	}
	req, _ := http.NewRequest(method, srv.URL+path, &raw)
	req.Header.Set("Accept", "application/vnd.koreader.v1+json")
	req.Header.Set("x-auth-user", "leitor")
	req.Header.Set("x-auth-key", key)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func update(doc, progress string, pct any) map[string]any {
	return map[string]any{"document": doc, "progress": progress, "percentage": pct, "device": "boox", "device_id": "1"}
}

func TestPartialMD5(t *testing.T) {
	data := make([]byte, 20000)
	for i := range data {
		data[i] = byte(i * 7 / 3)
	}
	f := filepath.Join(t.TempDir(), "f")
	os.WriteFile(f, data, 0o644)
	h := md5.New()
	for _, off := range []int{0, 1024, 4096, 16384} {
		h.Write(data[off : off+1024])
	}
	got, err := PartialMD5(f)
	if want := hex.EncodeToString(h.Sum(nil)); err != nil || got != want {
		t.Fatalf("got %s (%v), want %s", got, err, want)
	}
}

func TestAccount(t *testing.T) {
	_, srv, _, _ := setup(t)
	if code, _ := call(t, srv, "GET", "/users/auth", KeyFor("segredo"), nil); code != 200 {
		t.Errorf("login: %d", code)
	}
	for _, key := range []string{"", "segredo", KeyFor("errada")} {
		if code, _ := call(t, srv, "GET", "/users/auth", key, nil); code != 401 {
			t.Errorf("key %q: %d, want 401", key, code)
		}
		if code, _ := call(t, srv, "PUT", "/syncs/progress", key, update("abc", "1", 0.5)); code != 401 {
			t.Errorf("unauthenticated write: %d, want 401", code)
		}
	}
	if code, _ := call(t, srv, "POST", "/users/create", "", map[string]string{"username": "leitor", "password": KeyFor("segredo")}); code != 201 {
		t.Errorf("register with our account: %d, want 201", code)
	}
	if code, body := call(t, srv, "POST", "/users/create", "", map[string]string{"username": "outro", "password": "k"}); code != 402 || body["message"] == "" {
		t.Errorf("register someone else: %d %v, want 402", code, body)
	}
}

func TestSyncUpdatesLibrary(t *testing.T) {
	store, srv, id, file := setup(t)
	ctx, key := context.Background(), KeyFor("segredo")
	doc, _ := PartialMD5(file)

	if code, body := call(t, srv, "GET", "/syncs/progress/"+doc, key, nil); code != 200 || len(body) != 0 {
		t.Fatalf("never synced: %d %v, want 200 {}", code, body)
	}
	xp := "/body/DocFragment[2]/body/p[3]/text().0"
	if code, body := call(t, srv, "PUT", "/syncs/progress", key, update(doc, xp, 0.75)); code != 200 || body["document"] != doc {
		t.Fatalf("put: %d %v", code, body)
	}
	_, body := call(t, srv, "GET", "/syncs/progress/"+doc+"?position_kinds=locator,percentage", key, nil)
	if body["progress"] != xp || body["percentage"] != 0.75 || body["device"] != "boox" || body["timestamp"] == nil {
		t.Errorf("read back: %v", body)
	}
	b, _ := store.GetBook(ctx, id)
	if b.Progress != 75 || b.ReadStatus != "reading" {
		t.Errorf("book: %v%% %s, want 75 reading", b.Progress, b.ReadStatus)
	}
	p, _ := store.GetProgress(ctx, id)
	if p.Spine != 1 || p.Fraction < 0.49 || p.Fraction > 0.51 {
		t.Errorf("reader position: %+v, want the middle of chapter 2", p)
	}

	call(t, srv, "PUT", "/syncs/progress", key, update(doc, xp, 1))
	if b, _ = store.GetBook(ctx, id); b.ReadStatus != "read" {
		t.Errorf("finished book is %q", b.ReadStatus)
	}
	call(t, srv, "PUT", "/syncs/progress", key, update(doc, xp, 0.1))
	if b, _ = store.GetBook(ctx, id); b.ReadStatus != "read" {
		t.Errorf("reopening a read book made it %q", b.ReadStatus)
	}

	// Removing the book keeps the position, so readers still sync with each other.
	if err := store.DeleteBook(ctx, id); err != nil {
		t.Fatal(err)
	}
	if code, body := call(t, srv, "PUT", "/syncs/progress", key, update(doc, xp, 0.2)); code != 200 {
		t.Errorf("sync after delete: %d %v", code, body)
	}
	if last, _ := store.LastSync(ctx); last == nil || last.BookID != 0 {
		t.Errorf("last sync after delete: %+v", last)
	}
}

func TestMatchByNameAndMetadata(t *testing.T) {
	store, srv, id, _ := setup(t)
	key := KeyFor("segredo")
	for _, name := range []string{"Livro Teste.epub", "Livro_ Teste.epub", "Livro_ Teste - Ana Silva.epub"} {
		call(t, srv, "PUT", "/syncs/progress", key, update(md5Hex(name), "1", 0.3))
		if last, _ := store.LastSync(context.Background()); last.BookID != id {
			t.Errorf("file name %q was not matched", name)
		}
	}
	req := update("ffff", "1", 0.3)
	req["metadata"] = map[string]any{"filename": "x.epub", "title": "livro: teste", "authors": "Ana Silva"}
	call(t, srv, "PUT", "/syncs/progress", key, req)
	if last, _ := store.LastSync(context.Background()); last.BookID != id {
		t.Error("title and author were not matched")
	}

	// A second edition with the same title makes the title ambiguous.
	store.InsertBook(context.Background(), db.InsertBook{Title: "Livro: Teste", Authors: []string{"Ana Silva"}, Format: "epub", FileHash: "y"})
	call(t, srv, "PUT", "/syncs/progress", key, req)
	if last, _ := store.LastSync(context.Background()); last.BookID != 0 {
		t.Errorf("ambiguous title matched book %d", last.BookID)
	}
}

func TestRejectsBadInput(t *testing.T) {
	_, srv, _, _ := setup(t)
	for name, body := range map[string]map[string]any{
		"document":   update("../etc", "1", 0.5),
		"no percent": update("abc", "1", nil),
		"range":      update("abc", "1", 42),
		"empty":      update("abc", "", 0.5),
		"huge":       update("abc", strings.Repeat("x", 100<<10), 0.5),
	} {
		if code, _ := call(t, srv, "PUT", "/syncs/progress", KeyFor("segredo"), body); code != 403 {
			t.Errorf("%s: %d, want 403", name, code)
		}
	}
	if code, _ := call(t, srv, "PUT", "/syncs/progress", KeyFor("segredo"), map[string]any{"document": "pdf", "progress": 12, "percentage": 0.5, "device": "x"}); code != 200 {
		t.Errorf("numeric page: %d, want 200", code)
	}
}
