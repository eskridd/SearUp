package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/eskridd/SearUp/internal/config"
	"github.com/eskridd/SearUp/internal/engine"
	"github.com/eskridd/SearUp/internal/engine/drivers"
	"github.com/eskridd/SearUp/internal/engine/drivers/html_css"
	"github.com/eskridd/SearUp/internal/engine/drivers/json_api"
	"github.com/eskridd/SearUp/internal/engine/drivers/mediawiki"
	"github.com/eskridd/SearUp/internal/engine/drivers/opensearch"
	"github.com/eskridd/SearUp/internal/engine/drivers/rss_atom"
	"github.com/eskridd/SearUp/internal/server"
)

func main() {
	if err := run(); err != nil {
		slog.Error("searup exited with error", "error", err)
		os.Exit(1)
	}
}

var version = "dev"

func run() error {
	configPath := flag.String("config", "config/engines.yaml", "path to the engine configuration YAML")
	addr := flag.String("addr", "", "address to listen on, for example 0.0.0.0:8080")
	trustedProxies := flag.String("trusted-proxies", "", "comma-separated trusted proxy IPs or CIDRs")
	healthcheck := flag.Bool("healthcheck", false, "check the listening port and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return nil
	}

	var logOut *os.File = os.Stdout
	if v := os.Getenv("SEARUP_LOG_FILE"); v != "" {
		f, err := os.OpenFile(v, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			logOut = f
		}
	}
	log := slog.New(slog.NewTextHandler(logOut, nil))

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if *trustedProxies != "" {
		cfg.TrustedProxies = *trustedProxies
	}

	if *healthcheck {
		return checkHealth(cfg.Port)
	}

	drivers.Register("html_css", func(cfg drivers.Config) (engine.Engine, error) {
		return html_css.New(cfg)
	})
	drivers.Register("json_api", func(cfg drivers.Config) (engine.Engine, error) {
		return json_api.New(cfg)
	})
	drivers.Register("mediawiki", func(cfg drivers.Config) (engine.Engine, error) {
		return mediawiki.New(cfg)
	})
	drivers.Register("opensearch", func(cfg drivers.Config) (engine.Engine, error) {
		return opensearch.New(cfg)
	})
	drivers.Register("rss_atom", func(cfg drivers.Config) (engine.Engine, error) {
		return rss_atom.New(cfg)
	})

	engines, err := buildEngines(cfg)
	if err != nil {
		return err
	}

	srv, err := server.New(cfg, engines, log)
	if err != nil {
		return err
	}

	listenAddr := *addr
	if listenAddr == "" {
		listenAddr = ":" + cfg.Port
	}

	httpServer := &http.Server{
		Addr:              listenAddr,
		Handler:           srv.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("searup starting", "addr", listenAddr, "engines", len(engines))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-errCh:
		return err
	case sig := <-stop:
		log.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		return err
	}
	log.Info("searup stopped")
	return nil
}

func buildEngines(cfg config.Config) ([]engine.Engine, error) {
	var out []engine.Engine
	for _, ec := range cfg.Engines {
		if !ec.Enabled {
			continue
		}
		eng, err := drivers.Create(ec.Driver, drivers.Config{
			Name:        ec.Name,
			Driver:      ec.Driver,
			Category:    ec.Category,
			Bang:        ec.Bang,
			BaseURL:     ec.BaseURL,
			QueryParam:  ec.QueryParam,
			ResultLimit: ec.ResultLimit,
			Timeout:     ec.Timeout,
			Enabled:     ec.Enabled,
			APIKeyEnv:   ec.APIKeyEnv,
			Settings:    ec.Settings,
		})
		if err != nil {
			return nil, fmt.Errorf("engine %q: %w", ec.Name, err)
		}
		out = append(out, eng)
	}
	return out, nil
}

func checkHealth(port string) error {
	target := "127.0.0.1:" + port
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://127.0.0.1" + target + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned HTTP %d", resp.StatusCode)
	}
	return nil
}
