package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"hotreload/internal/engine"
)

const version = "1.0.0"

func main() {
	root := flag.String("root", ".", "Directory to watch for file changes (including all subfolders)")
	build := flag.String("build", "", "Command used to build the project when a change is detected")
	exec := flag.String("exec", "", "Command used to run the built server after a successful build")
	verbose := flag.Bool("v", false, "Enable verbose/debug logging")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "hotreload v%s — automatic rebuild and restart on file changes\n\n", version)
		fmt.Fprintf(os.Stderr, "Usage:\n  hotreload --root <dir> --build \"<cmd>\" --exec \"<cmd>\"\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExample:\n  hotreload --root .\\myproject --build \"go build -o .\\bin\\server .\\cmd\\server\" --exec \".\\bin\\server.exe\"\n")
	}
	flag.Parse()

	if *build == "" || *exec == "" {
		slog.Error("both --build and --exec flags are required")
		flag.Usage()
		os.Exit(1)
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
	})))

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		slog.Error("failed to resolve root path", "root", *root, "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("hotreload starting",
		"version", version,
		"root", absRoot,
		"build", *build,
		"exec", *exec,
	)

	eng := engine.New(absRoot, *build, *exec)
	if err := eng.Run(ctx); err != nil {
		slog.Error("engine exited with error", "err", err)
		os.Exit(1)
	}

	slog.Info("hotreload exited cleanly")
}
