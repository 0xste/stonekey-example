// Claims-demo shows what a service's claims gave it: a database, a secret and a bucket, whichever it has.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"
)

// show uses what a claim gave us, and says what came of it.
type show func(context.Context) (string, error)

func handler(claims map[string]show) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		for _, name := range slices.Sorted(maps.Keys(claims)) {
			said, err := claims[name](r.Context())
			if err != nil {
				log.Printf("%s: %v", name, err)
				said = "doesn't answer"
			}
			fmt.Fprintf(w, "%s: %s\n", name, said)
		}
	})
	// Not about the claims: a new copy of this program wouldn't bring a database back.
	mux.HandleFunc("GET /healthz", func(http.ResponseWriter, *http.Request) {})
	return mux
}

func main() {
	claims := map[string]show{}
	if os.Getenv("PGHOST") != "" {
		db, err := postgres()
		if err != nil {
			log.Fatal(err)
		}
		claims["postgres"] = db
	}
	if file := os.Getenv("SECRET_FILE"); file != "" {
		claims["secret"] = secret(file)
	}
	if os.Getenv("BUCKET_NAME") != "" {
		claims["bucket"] = bucket
	}
	srv := &http.Server{Addr: ":8080", Handler: handler(claims), ReadHeaderTimeout: 5 * time.Second}

	// Kubernetes stops a copy with SIGTERM: finish the requests that are open first.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		done <- srv.Shutdown(ctx)
	}()

	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if err := <-done; err != nil {
		log.Fatal(err)
	}
}
