package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"stock-alert-go/internal/config"
	"stock-alert-go/internal/monitor"
	"stock-alert-go/internal/yahoo"
)

const defaultConfigPath = "config.yaml"

func main() {
	configPath := flag.String("config", defaultConfigPath, "Path to config.yaml")
	once := flag.Bool("once", false, "Run one price check and exit")
	testAlert := flag.Bool("test-alert", false, "Fire notification and sound immediately")
	flag.Parse()

	if err := setupLogging(); err != nil {
		fmt.Fprintf(os.Stderr, "setup logging: %v\n", err)
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Load config: %v", err)
	}

	mon, err := monitor.New(cfg, yahoo.NewClient())
	if err != nil {
		log.Fatalf("Create monitor: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *testAlert {
		log.Printf("Running test alert")
		if err := mon.TestAlert(ctx); err != nil {
			log.Fatalf("Test alert failed: %v", err)
		}
		return
	}

	if *once {
		results, err := mon.RunOnce(ctx)
		for _, result := range results {
			alertSuffix := ""
			if result.Price < result.Threshold {
				alertSuffix = " (below threshold)"
			}
			fmt.Printf(
				"%s: %s%s\n",
				result.Symbol,
				monitor.FormatPrice(result.Price, cfg.CurrencyLabel),
				alertSuffix,
			)
		}
		if err != nil {
			log.Fatalf("One-time check failed: %v", err)
		}
		return
	}

	if err := mon.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatalf("Monitor stopped: %v", err)
	}
}

func setupLogging() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("home dir: %w", err)
	}

	logDir := filepath.Join(home, "Library", "Logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return fmt.Errorf("create log dir: %w", err)
	}

	logFile, err := os.OpenFile(filepath.Join(logDir, "stock-alert-go.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}

	log.SetFlags(log.LstdFlags)
	log.SetOutput(io.MultiWriter(os.Stdout, logFile))
	return nil
}
