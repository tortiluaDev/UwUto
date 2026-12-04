package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"uwuto/backend/internal/httpapi"
	"uwuto/backend/internal/objectstore"
	"uwuto/backend/internal/repository/sqlite"
	"uwuto/backend/internal/service"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	addr := flag.String("addr", env("UWUTO_ADDR", ":8080"), "HTTP listen address")
	db := flag.String("db", env("UWUTO_DB", "data/uwuto.db"), "SQLite path")
	web := flag.String("web", env("UWUTO_WEB", "../frontend/dist"), "built Vue SPA directory")
	migrate := flag.String("migrate", "", "up or down; apply migrations and exit")
	demo := flag.Bool("seed-demo", false, "insert explicit demo accounts and listings, then serve")
	flag.Parse()
	repo, err := sqlite.Open(*db)
	if err != nil {
		return err
	}
	defer repo.Close()
	if *migrate != "" {
		if *migrate == "down" {
			return repo.Down(context.Background())
		}
		if *migrate == "up" {
			return nil
		}
		return fmt.Errorf("migrate must be up or down")
	}
	objects, err := objectstore.New(env("MINIO_ENDPOINT", "localhost:9000"), os.Getenv("MINIO_ACCESS_KEY"), os.Getenv("MINIO_SECRET_KEY"), env("MINIO_BUCKET", "uwuto"), os.Getenv("MINIO_SECURE") == "true")
	var objectPort service.Objects
	if err != nil {
		log.Printf("MinIO disabled until configured: %v", err)
	} else {
		objectPort = objects
	}
	svc := service.New(repo, objectPort)
	if email := os.Getenv("ADMIN_EMAIL"); email != "" {
		if err = svc.BootstrapAdmin(context.Background(), email, os.Getenv("ADMIN_PASSWORD"), env("ADMIN_NAME", "Администратор")); err != nil {
			return err
		}
	}
	if *demo {
		if err = repo.SeedDemo(context.Background()); err != nil {
			return err
		}
		log.Print("Explicit demo seed enabled; demo student: anya@demo.uwuto.local")
	}
	handler := httpapi.New(svc, httpapi.Config{SecureCookie: os.Getenv("COOKIE_SECURE") == "true", WebDir: *web, RequireStudentVerification: os.Getenv("STUDENT_VERIFICATION_REQUIRED") == "true"})
	defer handler.Close()
	server := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 35 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		handler.Close()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Print(err)
		}
	}()
	log.Printf("UwUto listening on %s", *addr)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
