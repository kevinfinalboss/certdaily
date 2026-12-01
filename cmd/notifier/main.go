// Command notifier sends CertDaily's emails.
//
//	notifier send          send queued emails until stopped (a Deployment)
//	notifier run JOB       queue the emails of a scheduled job and exit (a CronJob):
//	                       streak-risk, streak-lost, review-due or weekly
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "time/tzdata"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentv1alpha1 "github.com/doublekt-corporate/certdaily/api/content/v1alpha1"
	"github.com/doublekt-corporate/certdaily/internal/catalog"
	"github.com/doublekt-corporate/certdaily/internal/mailer"
	"github.com/doublekt-corporate/certdaily/internal/notify"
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
	if err := run(log, os.Args[1:]); err != nil {
		log.Error("notifier stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger, args []string) error {
	if len(args) == 0 || (args[0] != "send" && (args[0] != "run" || len(args) != 2)) {
		return errors.New("usage: notifier send | notifier run streak-risk|streak-lost|review-due|weekly")
	}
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
	db, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer db.Close()

	n := &notify.Notifier{
		Store:     db,
		SiteURL:   env("PUBLIC_URL", "http://certdaily.localhost"),
		Location:  loc,
		Now:       time.Now,
		Log:       log,
		SendEvery: 600 * time.Millisecond, // Resend allows about 2 requests a second
	}

	if args[0] == "send" {
		addr := os.Getenv("SMTP_ADDR")
		if addr == "" {
			return errors.New("SMTP_ADDR is required")
		}
		n.Mailer = mailer.SMTP{
			Addr:     addr,
			User:     os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     env("MAIL_FROM", "CertDaily <oi@certdaily.localhost>"),
			ReplyTo:  os.Getenv("MAIL_REPLY_TO"),
		}
		log.Info("Sending queued emails", "smtp", addr)
		return n.Send(ctx)
	}

	// Jobs name lessons in emails, so they read the content.
	scheme := runtime.NewScheme()
	utilruntime.Must(contentv1alpha1.AddToScheme(scheme))
	c, err := client.New(ctrl.GetConfigOrDie(), client.Options{Scheme: scheme})
	if err != nil {
		return err
	}
	n.Catalog = catalog.New(c, env("CONTENT_NAMESPACE", "certdaily-content"))

	job := notify.Job(args[1])
	users, err := n.Run(ctx, job)
	if err != nil {
		return fmt.Errorf("job %s: %w", job, err)
	}
	log.Info("Ran notification job", "job", job, "users", users)
	return nil
}
