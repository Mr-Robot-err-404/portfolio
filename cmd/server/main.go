package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Mr-Robot-err-404/portfolio/writing"
	"github.com/gorilla/websocket"
)

const (
	MaxConnections      int64 = 128
	MaxConnectionsPerIP int   = 6
)

type Server struct {
	ctx         context.Context
	upgrader    *websocket.Upgrader
	presets     map[string][]byte
	connections atomic.Int64
	perIPMu     sync.Mutex
	perIP       map[string]int
}

func newServer() *Server {
	return &Server{
		ctx:      context.Background(),
		upgrader: &websocket.Upgrader{HandshakeTimeout: 10 * time.Second},
		presets:  makePresets(),
		perIP:    make(map[string]int),
	}
}

func (server *Server) acquire(addr string) bool {
	server.perIPMu.Lock()
	defer server.perIPMu.Unlock()

	if server.perIP[addr] >= MaxConnectionsPerIP {
		return false
	}
	server.perIP[addr]++
	return true
}

func (server *Server) release(addr string) {
	server.perIPMu.Lock()
	defer server.perIPMu.Unlock()

	if server.perIP[addr] <= 1 {
		delete(server.perIP, addr)
		return
	}
	server.perIP[addr]--
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel(),
	})))

	server := newServer()
	articles, pages := writing.ParseArticles()
	list := writing.ArticleList(articles)

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("web")))
	mux.Handle("GET /{$}", http.RedirectHandler("/portfolio/", http.StatusFound))

	mux.HandleFunc("GET /writing/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")
		page, ok := pages[slug]
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeHTML(w, page)
	})

	mux.HandleFunc("GET /rss.xml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
		w.Write(writing.BuildRSSFeed(articles))
	})

	mux.HandleFunc("GET /writing/{$}", func(w http.ResponseWriter, r *http.Request) {
		writeHTML(w, list)
	})
	mux.HandleFunc("/shell", server.websocket)

	httpServer := &http.Server{
		Addr:              ":4242",
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	slog.Info("portfolio listening",
		"addr", httpServer.Addr,
		"maxConnections", MaxConnections,
		"maxPerIP", MaxConnectionsPerIP,
	)
	slog.Error("server stopped", "error", httpServer.ListenAndServe())
}

func writeHTML(w http.ResponseWriter, html []byte) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(html)
}

func logLevel() slog.Level {
	if os.Getenv("DEBUG") != "" {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

func makePresets() map[string][]byte {
	presets := make(map[string][]byte)

	projects, err := projectsAscii()
	if err != nil {
		panic(fmt.Sprintf("failed to load ascii file: %s", err.Error()))
	}
	presets[AboutCommand] = profileAscii()
	presets[ContactCommand] = contactAscii()
	presets[ProjectsCommand] = []byte(projects)
	presets[HelpCommand] = helpMenu()
	return presets
}
