// Command api serves the learner-facing HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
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
	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/notify"
	"github.com/doublekt-corporate/certdaily/internal/session"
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
		// The catalog only reads content, so it can share the cached objects
		// instead of deep-copying every lesson and concept body on each request.
		// Code reading through it must never modify what it gets.
		DefaultUnsafeDisableDeepCopy: new(true),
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
	if _, err := contentCache.GetInformer(ctx, &contentv1alpha1.Concept{}); err != nil {
		return err
	}
	if !contentCache.WaitForCacheSync(ctx) {
		return errors.New("content cache did not sync")
	}

	maxActiveLabs, err := strconv.Atoi(env("LABS_MAX_ACTIVE", "10"))
	if err != nil {
		return fmt.Errorf("LABS_MAX_ACTIVE: %w", err)
	}
	auth, err := authConfig(ctx, log, db)
	if err != nil {
		return err
	}

	cat := catalog.New(contentCache, namespace)
	api := &httpapi.Server{
		Catalog:       cat,
		Store:         db,
		Labs:          labsClient,
		LabsNamespace: env("LABS_NAMESPACE", "certdaily-labs"),
		MaxActiveLabs: maxActiveLabs,
		Location:      loc,
		Auth:          auth,
		// The API only queues emails, such as the welcome email; the notifier sends them.
		Notifier: &notify.Notifier{
			Store: db, Catalog: cat, SiteURL: auth.PublicURL.String(), Location: loc, Now: time.Now, Log: log,
		},
		Media: media(),
		Now:   time.Now,
		Log:   log,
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

func authConfig(ctx context.Context, log *slog.Logger, db *store.Store) (httpapi.Auth, error) {
	public, err := url.Parse(env("PUBLIC_URL", "http://certdaily.localhost"))
	if err != nil || (public.Scheme != "http" && public.Scheme != "https") || public.Host == "" {
		return httpapi.Auth{}, fmt.Errorf("PUBLIC_URL must be an http(s) URL, got %q", os.Getenv("PUBLIC_URL"))
	}
	public.Path, public.RawQuery, public.Fragment = "", "", ""

	mode := httpapi.Mode(env("AUTH_MODE", string(httpapi.ModeSingle)))
	if mode != httpapi.ModeSingle && mode != httpapi.ModeMulti {
		return httpapi.Auth{}, fmt.Errorf("AUTH_MODE must be single or multi, got %q", mode)
	}
	a := httpapi.Auth{
		Mode:           mode,
		PublicURL:      public,
		Cookies:        session.Cookies{Secure: public.Scheme == "https"},
		TrustProxy:     os.Getenv("TRUST_PROXY") == "true",
		ClientIPHeader: os.Getenv("CLIENT_IP_HEADER"),
	}
	if addr := os.Getenv("SMTP_ADDR"); addr != "" {
		a.Mailer = mailer.SMTP{
			Addr:     addr,
			User:     os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     env("MAIL_FROM", "CertDaily <oi@certdaily.localhost>"),
			ReplyTo:  os.Getenv("MAIL_REPLY_TO"),
		}
	} else {
		if a.Cookies.Secure && mode == httpapi.ModeMulti {
			return a, errors.New("SMTP_ADDR is required when PUBLIC_URL is https and AUTH_MODE is multi")
		}
		log.Warn("SMTP_ADDR is not set: emails are written to the log")
		a.Mailer = mailer.Log{Log: log}
	}

	if mode == httpapi.ModeSingle {
		// Reminders and reports go to this address when SMTP is set.
		email := env("OWNER_EMAIL", "owner@certdaily.localhost")
		if a.OwnerID, err = db.EnsureOwner(ctx, email); err != nil {
			return a, fmt.Errorf("OWNER_EMAIL: %w", err)
		}
		log.Warn("Single-user mode: anyone who reaches the site is the owner, so keep it on a private network",
			"publicURL", public.String(), "owner", a.OwnerID)
		return a, nil
	}
	log.Info("Configured sign-in", "mode", mode, "publicURL", public.String())
	return a, nil
}

// media is content/media, plus the files in EXTRA_MEDIA_DIR when it is set,
// such as icons for private tracks mounted from ConfigMaps. Files in
// content/media win over files with the same path.
func media() fs.FS {
	dir := os.Getenv("EXTRA_MEDIA_DIR")
	if dir == "" {
		return content.Media()
	}
	return content.Overlay(content.Media(), os.DirFS(dir))
}
