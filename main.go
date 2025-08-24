package main

import (
	"context"
	"crypto/subtle"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"
)

var (
	listenAddr = getEnv("LISTEN_ADDR", ":8282")
	repo       = Reprepro{Path: getEnv("REPREPRO_BASE_DIR", "/srv/repo")}
	authToken  = getEnv("AUTH_TOKEN", "")
	validDists map[string]struct{}
	version    = "dev"
	commit     = "none"
	date       = "unknown"
)

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	var showVersion bool
	// Support GNU-style --version before invoking flag parsing
	for _, a := range os.Args[1:] {
		if a == "--version" {
			fmt.Printf("reprepro-api %s (commit %s, built %s)\n", version, commit, date)
			return
		}
	}
	flag.BoolVar(&showVersion, "v", false, "print version and exit")
	flag.BoolVar(&showVersion, "version", false, "print version and exit")
	flag.Parse()
	if showVersion {
		fmt.Printf("reprepro-api %s (commit %s, built %s)\n", version, commit, date)
		return
	}

	if authToken == "" {
		log.Fatal("AUTH_TOKEN environment variable must be set for authentication")
	}

	// Discover valid distributions once at startup
	dists, err := repo.ListCodenames(context.Background())
	if err != nil {
		log.Fatalf("failed to list valid distributions: %v", err)
	}
	validDists = make(map[string]struct{}, len(dists))
	for _, d := range dists {
		if d == "" {
			continue
		}
		validDists[d] = struct{}{}
		validDists[d+"-stable"] = struct{}{}
	}
	if len(validDists) == 0 {
		log.Fatal("no distributions returned by 'reprepro _listcodenames'")
	}

	mux := http.NewServeMux()
	mux.Handle("/upload", authMiddleware(http.HandlerFunc(handleDebUpload)))

	srv := &http.Server{
		Addr:              listenAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Error starting or closing listener:
			log.Fatalf("HTTP server ListenAndServe: %v", err)
		}
	}()

	// Wait for a termination signal
	<-ctx.Done()
	log.Printf("shutdown signal received, shutting down HTTP server")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		// Error from closing listeners, or context timeout
		log.Printf("HTTP server Shutdown: %v", err)
	}
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "missing or invalid Authorization header", http.StatusUnauthorized)
			return
		}
		token := strings.TrimPrefix(h, "Bearer ")
		if subtle.ConstantTimeCompare([]byte(token), []byte(authToken)) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleDebUpload(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPut {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	defer req.Body.Close()

	tmpFile, err := os.CreateTemp("", "upload")
	if err != nil {
		http.Error(w, "failed to create temp directory: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer tmpFile.Close()
	defer os.Remove(tmpFile.Name())
	// grab file from the body, store in tmpFile
	if _, err := io.Copy(tmpFile, req.Body); err != nil {
		http.Error(w, "failed to copy file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpFile.Sync(); err != nil {
		http.Error(w, "failed to sync file: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// pull dist from distribution in the request
	dist := req.URL.Query().Get("distribution")
	if dist == "" {
		http.Error(w, "missing 'distribution' query parameter", http.StatusBadRequest)
		return
	}
	if _, ok := validDists[dist]; !ok {
		http.Error(w, "invalid 'distribution' value; valid distributions: "+validDistsCSV(), http.StatusBadRequest)
		return
	}

	stdout, stderr, err := repo.IncludeDeb(req.Context(), dist, tmpFile.Name())
	if err != nil {
		http.Error(w, "failed to include deb: "+err.Error()+"\nstdout:\n"+stdout+"\nstderr:\n"+stderr, http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

// validDistsCSV returns a sorted, comma-separated list of valid distributions.
func validDistsCSV() string {
	if len(validDists) == 0 {
		return ""
	}

	var keys []string
	for k := range validDists {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}
