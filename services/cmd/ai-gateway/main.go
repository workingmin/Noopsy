// Command ai-gateway serves the L1 model gateway on port 9201 by default.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/workingmin/noopsy/services/internal/aigateway"
	"github.com/workingmin/noopsy/services/internal/platform/appinfo"
	"github.com/workingmin/noopsy/services/internal/platform/config"
	"github.com/workingmin/noopsy/services/internal/platform/logx"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "tap-ai-gateway: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	flags := flag.NewFlagSet("tap-ai-gateway", flag.ContinueOnError)
	showVersion := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(os.Args[1:]); err != nil {
		return err
	}

	cfg, err := config.LoadAIGateway()
	if err != nil {
		return err
	}
	log := logx.New(appinfo.ServiceAIGateway, cfg.Env, cfg.LogLevel)
	if *showVersion {
		fmt.Printf("%s %s\n", appinfo.ServiceAIGateway, aigateway.Version)
		return nil
	}

	channels, err := aigateway.ParseChannelsJSON(cfg.ChannelsJSON)
	if err != nil {
		return err
	}
	server, err := aigateway.New(aigateway.Config{
		Env:             cfg.Env,
		Addr:            cfg.Addr,
		Token:           cfg.Token,
		Channels:        channels,
		MaxBodyBytes:    cfg.MaxBodyBytes,
		ShutdownTimeout: cfg.ShutdownTimeout,
	}, log)
	if err != nil {
		return err
	}
	if len(channels) == 0 {
		log.Warn("no_model_channels", "hint", "set LLM_CHANNELS to an upstream JSON array")
	}
	if cfg.Token == "" {
		log.Warn("gateway_token_empty", "hint", "LLM_GATEWAY_TOKEN is required outside development")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    1 << 20,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("ai_gateway_listening", "addr", cfg.Addr, "channels", len(channels), "version", aigateway.Version)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Info("shutdown_requested")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	return httpServer.Shutdown(shutdownCtx)
}
