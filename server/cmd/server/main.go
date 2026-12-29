package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"starter/bootstrap"
	"starter/config"
	"starter/router"
)

func newLogger(out io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == "error" {
				return slog.Attr{}
			}
			return a
		},
	}))
}

func main() {
	slog.SetDefault(newLogger(os.Stdout))
	gin.SetMode(gin.ReleaseMode)
	if err := run(); err != nil {
		slog.Error("服务命令执行失败", "errorType", fmt.Sprintf("%T", err))
		os.Exit(1)
	}
}

func run() error {
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	cfg, err := config.Load(command)
	if err != nil {
		return err
	}
	db, err := bootstrap.Open(cfg)
	if err != nil {
		return err
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	pool.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	pool.SetConnMaxLifetime(cfg.Database.ConnectionLifetime)
	switch command {
	case "migrate":
		return bootstrap.Migrate(pool, cfg.Database.Migrations)
	case "seed":
		return bootstrap.Seed(db, cfg.Security.AdminPassword)
	case "serve":
	default:
		return fmt.Errorf("未知命令 %s", command)
	}
	files, err := config.LoadFiles()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	handler, err := router.New(ctx, db, cfg.Security.JWTSecret, cfg.Security.SecureCookie, files)
	if err != nil {
		return err
	}
	server := http.Server{Addr: cfg.Server.Address, Handler: handler, ReadTimeout: cfg.Server.ReadTimeout, WriteTimeout: cfg.Server.WriteTimeout, IdleTimeout: cfg.Server.IdleTimeout}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(timeout)
	}
}
