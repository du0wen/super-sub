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
	"strings"
	"syscall"
	"time"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/jsruntime"
	"super-sub/internal/producer"
	"super-sub/internal/profile"
	"super-sub/internal/server"
	"super-sub/internal/server/handler"
	"super-sub/internal/service"
	"super-sub/internal/store/sqlite"
)

func main() {
	var (
		configPath       = flag.String("config", "", "path to YAML config file")
		mode             = flag.String("mode", "", "server mode: stateless or full")
		listen           = flag.String("listen", "", "listen host")
		port             = flag.Int("port", 0, "listen port")
		webDir           = flag.String("web-dir", "", "optional static web UI directory")
		dbPath           = flag.String("db", "", "SQLite database path (full mode)")
		allowPriv        = flag.Bool("allow-private-ip", false, "allow fetcher to access private/local IPs (disables SSRF private IP block)")
		showVersion      = flag.Bool("version", false, "print version and exit")
		showVersionShort = flag.Bool("v", false, "print version and exit (shorthand)")
	)
	flag.Usage = func() {
		out := flag.CommandLine.Output()
		_, _ = fmt.Fprintf(out, "super-sub %s - Unified proxy subscription manager and converter\n\n", handler.Version)
		_, _ = fmt.Fprintf(out, "Usage:\n  super-sub [flags]\n  super-sub [version|help]\n\nFlags:\n")
		flag.PrintDefaults()
		_, _ = fmt.Fprintf(out, "\nExamples:\n")
		_, _ = fmt.Fprintf(out, "  super-sub -mode full -port 25500 -web-dir web\n")
		_, _ = fmt.Fprintf(out, "  super-sub -mode stateless -port 25500 -web-dir web\n")
		_, _ = fmt.Fprintf(out, "  super-sub -config /data/config.yaml\n")
	}
	flag.Parse()

	if *showVersion || *showVersionShort || (flag.NArg() > 0 && strings.EqualFold(flag.Arg(0), "version")) {
		fmt.Printf("super-sub %s\n", handler.Version)
		return
	}
	if flag.NArg() > 0 && strings.EqualFold(flag.Arg(0), "help") {
		flag.CommandLine.SetOutput(os.Stdout)
		flag.Usage()
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}
	cfg.ApplyOverrides(*mode, *listen, *port, *webDir, *dbPath)
	if *allowPriv {
		cfg.Fetcher.AllowPrivateIP = true
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	fetchClient, err := fetcher.NewClient(cfg.Fetcher, cfg.Cache)
	if err != nil {
		logger.Error("failed to initialize fetcher", "err", err)
		os.Exit(1)
	}

	reg := producer.NewRegistry()
	profEngine := profile.NewEngine(fetchClient, cfg.Cache.RulesetTTL)
	tplRenderer := profile.NewPongo2Renderer()
	var jsSandbox *jsruntime.Sandbox
	if cfg.JS.Enabled {
		jsSandbox = jsruntime.NewSandbox(cfg.JS.Timeout)
	}
	convertSvc := service.NewConvertService(fetchClient, reg, profEngine, tplRenderer, jsSandbox, cfg.Profile)

	var statefulSvc *service.StatefulService
	if strings.EqualFold(cfg.Mode, "full") {
		st, err := sqlite.Open(cfg.DBPath)
		if err != nil {
			logger.Error("failed to open sqlite store", "db", cfg.DBPath, "err", err)
			os.Exit(1)
		}
		defer func() { _ = st.Close() }()
		statefulSvc = service.NewStatefulService(st, fetchClient, reg, profEngine, jsSandbox, cfg.Profile)
		logger.Info("sqlite store initialized", "db", cfg.DBPath)
	}

	router := server.NewRouter(cfg, convertSvc, statefulSvc)

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting super-sub", "version", handler.Version, "addr", cfg.Addr(), "mode", cfg.Mode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down super-sub...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
	}
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
