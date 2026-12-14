package freebooks

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGutenbergName(t *testing.T) {
	cases := map[string]string{
		"Assis, Machado de":  "Machado de Assis",
		"Austen, Jane":       "Jane Austen",
		"Homer":              "Homer",
		"Tolstoy, Leo, graf": "Tolstoy, Leo, graf",
	}
	for in, want := range cases {
		if got := gutenbergName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestDownloadRejectsForeignIDs(t *testing.T) {
	c := New()
	for _, tc := range []struct{ source, id string }{
		{Gutenberg, "../../etc/passwd"},
		{Gutenberg, "-5"},
		{Gutenberg, "https://evil.example/book.epub"},
		{Standard, "/ebooks/jane-austen/pride-and-prejudice"},
		{"zlib", "1"},
	} {
		if _, _, err := c.Download(context.Background(), tc.source, tc.id); err == nil {
			t.Errorf("%s %q should be rejected", tc.source, tc.id)
		}
	}
}

func TestParseStandardSearch(t *testing.T) {
	page := `<ol><li typeof="schema:Book" about="/ebooks/charles-dickens/barnaby-rudge">
	<img src="/images/covers/x/cover@2x.jpg" alt="" property="schema:image" height="335"/>
	<p><a href="/ebooks/charles-dickens/barnaby-rudge" property="schema:url"><span property="schema:name">Barnaby Rudge</span></a></p>
	<p class="author" typeof="schema:Person" property="schema:author" resource="/ebooks/charles-dickens"><a href="https://standardebooks.org/ebooks/charles-dickens" property="schema:url"><span property="schema:name">Charles Dickens</span></a></p>
	</li></ol>`
	m := seItem.FindAllStringSubmatch(page, -1)
	if len(m) != 1 || m[0][1] != "/ebooks/charles-dickens/barnaby-rudge" {
		t.Fatalf("items: %v", m)
	}
	if got := seTitle.FindStringSubmatch(m[0][2]); got == nil || got[1] != "Barnaby Rudge" {
		t.Errorf("title: %v", got)
	}
	if got := seAuthor.FindStringSubmatch(m[0][2]); got == nil || got[1] != "Charles Dickens" {
		t.Errorf("author: %v", got)
	}
}

func TestFirstAnswer(t *testing.T) {
	answer := func(id string, wait time.Duration, err error) func() ([]Result, error) {
		return func() ([]Result, error) {
			time.Sleep(wait)
			return []Result{{ID: id}}, err
		}
	}
	fail := errors.New("x")
	const wait, long = 20 * time.Millisecond, 400 * time.Millisecond
	for name, tc := range map[string]struct {
		main, backup func() ([]Result, error)
		want         string
	}{
		"main answers":         {answer("main", 0, nil), answer("backup", 0, nil), "main"},
		"main fails":           {answer("main", 0, fail), answer("backup", 0, nil), "backup"},
		"main is slow":         {answer("main", long, nil), answer("backup", 0, nil), "backup"},
		"backup fails":         {answer("main", 2*wait, nil), answer("backup", 0, fail), "main"},
		"both fail, main slow": {answer("main", 2*wait, fail), answer("backup", 0, fail), ""},
		"both fail":            {answer("main", 0, fail), answer("backup", 0, fail), ""},
	} {
		res, err, err2 := firstAnswer(wait, tc.main, tc.backup)
		if tc.want == "" {
			if err == nil || err2 == nil {
				t.Errorf("%s: no errors", name)
			}
		} else if (err != nil && err2 != nil) || res[0].ID != tc.want {
			t.Errorf("%s: %v %v %v", name, res, err, err2)
		}
	}
}
