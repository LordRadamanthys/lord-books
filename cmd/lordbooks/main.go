package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	lordbooks "github.com/LordRadamanthys/lord-books"
	"github.com/LordRadamanthys/lord-books/internal/db"
	"github.com/LordRadamanthys/lord-books/internal/library"
	"github.com/LordRadamanthys/lord-books/internal/metadata"
	"github.com/LordRadamanthys/lord-books/internal/server"
	"github.com/LordRadamanthys/lord-books/internal/settings"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8484", "endereço do servidor")
	dataDir := flag.String("data", defaultDataDir(), "diretório de dados (banco e biblioteca)")
	googleKey := flag.String("google-key", os.Getenv("LORDBOOKS_GOOGLE_KEY"), "chave da API do Google Books (opcional)")
	openPage := flag.Bool("open", false, "abre a página no navegador; se o Lord Books já estiver rodando, só abre a página")
	flag.Parse()

	// Listening comes first so a second start never touches a database already in use.
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		if *openPage && alreadyRunning(*addr) {
			openBrowser("http://" + *addr)
			return
		}
		log.Fatalf("não foi possível usar o endereço %s: %v", *addr, err)
	}

	if err := os.MkdirAll(*dataDir, 0o755); err != nil {
		log.Fatalf("criar diretório de dados: %v", err)
	}

	dbPath := filepath.Join(*dataDir, "lordbooks.db")
	store, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("abrir banco: %v", err)
	}
	defer store.Close()

	cfg, err := settings.Load(*dataDir)
	if err != nil {
		log.Fatalf("carregar configurações: %v", err)
	}

	lib := library.New(store, *dataDir)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	handler, stopNetwork := server.New(lordbooks.WebFS(), store, lib, metadata.New(*googleKey), cfg, stop)
	httpSrv := &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}

	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		// Disconnect a Wi-Fi reader cleanly and close the LAN ports before exiting.
		stopNetwork()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("Lord Books rodando em http://%s", *addr)
	log.Printf("Dados em %s", *dataDir)
	if *openPage {
		openBrowser("http://" + *addr)
	}
	if err := httpSrv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-done // let open requests finish before the database closes
}

// alreadyRunning reports whether the program using addr is Lord Books.
func alreadyRunning(addr string) bool {
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get("http://" + addr + "/")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	page, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return strings.Contains(string(page), "<title>Lord Books</title>")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	// Not waited for: on Linux xdg-open can stay running as long as the browser does.
	if err := cmd.Start(); err != nil {
		log.Printf("não foi possível abrir o navegador; acesse %s", url)
	}
}

func defaultDataDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".lordbooks")
}
