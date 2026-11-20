package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/FabianTrafada/web-hmdtif-be/internal/api"
	"github.com/FabianTrafada/web-hmdtif-be/internal/config"
	"github.com/FabianTrafada/web-hmdtif-be/internal/storage"
	"github.com/FabianTrafada/web-hmdtif-be/internal/store"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("gagal membuat pool: %v", err)
	}
	defer pool.Close()

	// Object storage opsional: kalau env belum di-inject, server tetap jalan
	// tanpa endpoint /api/files.
	var objStore api.ObjectStore
	st, err := storage.New(ctx)
	if err != nil {
		log.Printf("object storage tidak aktif: %v", err)
	} else {
		objStore = st
		log.Printf("object storage aktif: bucket %s", st.Bucket())
	}

	deps := &api.Deps{Pool: pool, Storage: objStore}

	mux := http.NewServeMux()
	h := api.NewAPI(mux, deps)

	// Satu baris per pemilik modul. Jangan ubah urutannya.
	api.RegisterA(h, deps)
	api.RegisterB(h, deps)
	api.RegisterFiles(h, deps)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.SecurityHeaders(mux, cfg.SecureCookie),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on http://localhost:%s  (docs: /docs)", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
