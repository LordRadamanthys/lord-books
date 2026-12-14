// Package kosync is a KOReader progress sync server (the "kosync" protocol), so KOReader
// and compatible firmwares such as CrossPoint on the Xteink report the reading position
// to the library. It has one account and runs on its own port, only while turned on.
package kosync

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/LordRadamanthys/lord-books/internal/db"
)

// Account is the login readers use. Key is the MD5 of the password, which is what the
// protocol sends; the password itself is never stored.
type Account struct {
	User string
	Key  string
}

// KeyFor derives the key readers send for a password.
func KeyFor(password string) string { return md5Hex(password) }

type Server struct {
	store *db.DB
	text  func(pt, en string) string // picks the interface language

	mu      sync.Mutex
	http    *http.Server
	port    int
	account Account

	saveMu sync.Mutex // keeps positions in arrival order
}

func New(store *db.DB, text func(pt, en string) string) *Server {
	return &Server{store: store, text: text}
}

type Last struct {
	Title     string  `json:"title"`
	BookID    int     `json:"book_id"` // 0 when the book is not in the library
	Device    string  `json:"device"`
	Percent   float64 `json:"percent"`
	Timestamp int64   `json:"timestamp"`
}

type Status struct {
	Running bool     `json:"running"`
	Port    int      `json:"port"`
	URLs    []string `json:"urls"`
	Last    *Last    `json:"last,omitempty"`
}

func (s *Server) Start(port int, account Account) error {
	if account.User == "" || account.Key == "" {
		return errors.New("defina um usuário e uma senha para a sincronização")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.http != nil {
		return nil
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return fmt.Errorf("não foi possível abrir a porta %d: %w", port, err)
	}
	s.port, s.account = port, account
	s.http = &http.Server{
		Handler:           s.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       20 * time.Second,
	}
	go func(h *http.Server) {
		if err := h.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("kosync: %v", err)
		}
	}(s.http)
	log.Printf("kosync: progress sync on port %d", port)
	return nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	h := s.http
	s.http = nil
	s.mu.Unlock()
	if h != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		h.Shutdown(ctx)
	}
}

func (s *Server) Status(ctx context.Context, addrs []string) Status {
	s.mu.Lock()
	st := Status{Running: s.http != nil, Port: s.port}
	s.mu.Unlock()
	if st.Running {
		for _, a := range addrs {
			st.URLs = append(st.URLs, fmt.Sprintf("http://%s:%d", a, st.Port))
		}
	}
	if p, err := s.store.LastSync(ctx); err == nil && p != nil {
		st.Last = &Last{Title: p.Title, BookID: p.BookID, Device: p.Device, Percent: p.Percentage * 100, Timestamp: p.Timestamp}
		if p.BookID > 0 {
			if b, err := s.store.GetBook(ctx, p.BookID); err == nil {
				st.Last.Title = b.Title
			}
		}
	}
	return st
}

// Error codes of the reference server.
const (
	errInternal     = 2000
	errUnauthorized = 2001
	errUserExists   = 2002
	errFields       = 2003
	errDocument     = 2004
)

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthcheck", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"state": "OK"})
	})
	mux.HandleFunc("POST /users/create", s.createUser)
	mux.HandleFunc("GET /users/auth", s.auth(func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"authorized": "OK"})
	}))
	mux.HandleFunc("GET /syncs/progress/{document}", s.auth(s.getProgress))
	mux.HandleFunc("PUT /syncs/progress", s.auth(s.putProgress))
	return logRequests(mux)
}

func (s *Server) allowed(user, key string) bool {
	s.mu.Lock()
	acc := s.account
	s.mu.Unlock()
	okUser := subtle.ConstantTimeCompare([]byte(user), []byte(acc.User))
	okKey := subtle.ConstantTimeCompare([]byte(strings.ToLower(key)), []byte(acc.Key))
	return okUser&okKey == 1
}

func (s *Server) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.allowed(r.Header.Get("x-auth-user"), r.Header.Get("x-auth-key")) {
			fail(w, 401, errUnauthorized, s.text("Usuário ou senha incorretos.", "Wrong user or password."))
			return
		}
		next(w, r)
	}
}

// createUser never creates anything: the account is the one set in Lord Books. Signing up
// with it succeeds, so either button on the reader ("register" or "login") works.
func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	if !s.allowed(req.Username, req.Password) {
		fail(w, 402, errUserExists, s.text("Use o usuário e a senha definidos no Lord Books.", "Use the user and password set in Lord Books."))
		return
	}
	reply(w, 201, map[string]any{"username": req.Username})
}

var validDocument = regexp.MustCompile(`^[A-Za-z0-9_]{1,128}$`)

func (s *Server) getProgress(w http.ResponseWriter, r *http.Request) {
	p, err := s.store.GetSyncPosition(r.Context(), r.PathValue("document"))
	if err != nil {
		log.Printf("kosync: %v", err)
		fail(w, 500, errInternal, s.text("Erro interno.", "Internal error."))
		return
	}
	if p == nil {
		// Readers take an empty object as "nothing synced yet".
		reply(w, 200, map[string]any{})
		return
	}
	reply(w, 200, map[string]any{
		"document": p.Document, "progress": p.Progress, "percentage": p.Percentage,
		"device": p.Device, "device_id": p.DeviceID, "timestamp": p.Timestamp,
	})
}

func (s *Server) putProgress(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Document   string          `json:"document"`
		Progress   json.RawMessage `json:"progress"`
		Percentage *float64        `json:"percentage"`
		Device     string          `json:"device"`
		DeviceID   string          `json:"device_id"`
		Metadata   json.RawMessage `json:"metadata"`
	}
	if !s.decode(w, r, &req) {
		return
	}
	if !validDocument.MatchString(req.Document) {
		fail(w, 403, errDocument, s.text("Campo 'document' inválido.", "Invalid 'document' field."))
		return
	}
	// KOReader sends a string; a few clients send a PDF page as a bare number.
	progress := string(req.Progress)
	var str string
	if json.Unmarshal(req.Progress, &str) == nil {
		progress = str
	}
	if progress == "" || progress == "null" || len(progress) > 4096 || req.Percentage == nil ||
		*req.Percentage < 0 || *req.Percentage > 1.001 || req.Device == "" {
		fail(w, 403, errFields, s.text("Requisição inválida.", "Invalid request."))
		return
	}
	var meta metadata // best effort: a shape we don't know must not block the sync
	json.Unmarshal(req.Metadata, &meta)

	// The reader may drop the connection early; what it sent is still worth saving.
	ctx := context.WithoutCancel(r.Context())
	s.saveMu.Lock()
	defer s.saveMu.Unlock()
	pos := db.SyncPosition{
		Document: req.Document, Progress: progress, Percentage: min(1, *req.Percentage),
		Device: clip(req.Device), DeviceID: clip(req.DeviceID), Title: clip(meta.Title), Timestamp: time.Now().Unix(),
	}
	if pos.Title == "" {
		pos.Title = clip(meta.Filename)
	}
	var local db.Progress
	id, err := s.findBook(ctx, req.Document, meta)
	if err == nil && id > 0 {
		var b *db.Book
		if b, err = s.store.GetBook(ctx, id); err == nil {
			pos.BookID = id
			local = localPosition(b, progress, pos.Percentage)
		}
	}
	if err == nil {
		err = s.store.SaveSyncPosition(ctx, pos, local)
	}
	if err != nil {
		log.Printf("kosync: %v", err)
		fail(w, 500, errInternal, s.text("Erro interno.", "Internal error."))
		return
	}
	reply(w, 200, map[string]any{"document": pos.Document, "timestamp": pos.Timestamp})
}

func clip(s string) string {
	if r := []rune(s); len(r) > 200 {
		return string(r[:200])
	}
	return s
}

func (s *Server) decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v); err != nil {
		fail(w, 403, errFields, s.text("Requisição inválida.", "Invalid request."))
		return false
	}
	return true
}

func reply(w http.ResponseWriter, status int, v any) {
	// KOReader's client only parses the body when it is labelled as JSON.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, status, code int, msg string) {
	reply(w, status, map[string]any{"code": code, "message": msg})
}

type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// logRequests helps find out why a reader fails to sync, since they rarely say.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &recorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		log.Printf("kosync: %s %s %s -> %d (user=%v, agent=%q)", r.RemoteAddr, r.Method, r.URL.Path, rec.status, r.Header.Get("x-auth-user") != "", r.UserAgent())
	})
}
