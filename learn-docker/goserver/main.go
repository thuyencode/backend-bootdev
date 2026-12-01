package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlePage)

	port := Getenv("PORT", "8991")
	srv := http.Server{
		Handler:      mux,
		Addr:         ":" + port,
		WriteTimeout: 30 * time.Second,
		ReadTimeout:  30 * time.Second,
	}

	srvErrCh := make(chan error, 1)
	go func() {
		slog.Info("HTTP server listening", "address", port)
		srvErrCh <- srv.ListenAndServe()
	}()

	shutdownSigCh := make(chan os.Signal, 1)
	signal.Notify(shutdownSigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-srvErrCh:
		slog.Error("Failed to start HTTP server", "error", err)
	case sig := <-shutdownSigCh:
		slog.Info("Shutting down HTTP server due to", "signal", sig.String())

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("Failed to shut HTTP server down", "error", err)
			if err := srv.Close(); err != nil {
				slog.Error("Failed to close HTTP server", "error", err)
			}
		}
	}
}

func handlePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(200)

	page := fmt.Sprintf(`<html>
<head></head>
<body>
	<p> Hello from Docker! I'm a Go server. </p>
	<small>Built with %s</small>
</body>
</html>
`, runtime.Version())

	w.Write([]byte(page))
}

func Getenv(key string, defaultValue string) string {
	value, exist := os.LookupEnv(key)
	if !exist {
		return defaultValue
	}
	return value
}
