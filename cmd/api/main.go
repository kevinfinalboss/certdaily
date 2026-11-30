// Command api serves the learner-facing HTTP API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	labsv1alpha1 "github.com/doublekt-corporate/certdaily/api/labs/v1alpha1"
	"github.com/doublekt-corporate/certdaily/content"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/httpapi"
	"github.com/doublekt-corporate/certdaily/internal/store"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	loc, err := time.LoadLocation(env("TIMEZONE", "America/Sao_Paulo"))
	if err != nil {
		return err
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	namespace := env("CONTENT_NAMESPACE", "certdaily-content")

	db, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.Migrate(ctx); err != nil {
		return err
	}

	scheme := runtime.NewScheme()
	utilruntime.Must(contentv1alpha1.AddToScheme(scheme))
	utilruntime.Must(labsv1alpha1.AddToScheme(scheme))
	cfg := ctrl.GetConfigOrDie()
	labsClient, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return err
	}
	contentCache, err := cache.New(cfg, cache.Options{
		Scheme:            scheme,
		DefaultNamespaces: map[string]cache.Config{namespace: {}},
	})
	if err != nil {
		return err
	}
	go func() {
		if err := contentCache.Start(ctx); err != nil {
			log.Error("content cache stopped", "err", err)
			stop()
		}
	}()
	if _, err := contentCache.GetInformer(ctx, &contentv1alpha1.Track{}); err != nil {
		return err
	}
	if _, err := contentCache.GetInformer(ctx, &contentv1alpha1.Lesson{}); err != nil {
		return err
	}
	if _, err := contentCache.GetInformer(ctx, &labsv1alpha1.LabTemplate{}); err != nil {
		return err
	}
	if !contentCache.WaitForCacheSync(ctx) {
		return errors.New("content cache did not sync")
	}

	api := &httpapi.Server{
		Catalog:       catalog.New(contentCache, namespace),
		Store:         db,
		Labs:          labsClient,
		LabsNamespace: env("LABS_NAMESPACE", "certdaily-labs"),
		Location:      loc,
		DevUser:       env("DEV_USER", "dev"),
		Media:         content.Media(),
		Now:           time.Now,
		Log:           log,
	}
	srv := &http.Server{
		Addr:              env("ADDR", ":8080"),
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("api listening", "addr", srv.Addr, "contentNamespace", namespace)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}
