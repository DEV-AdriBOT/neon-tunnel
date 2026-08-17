package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/DEV-AdriBOT/neon-tunnel/internal/agent"
)

type serviceFlags map[string]string

func (s serviceFlags) String() string { return fmt.Sprint(map[string]string(s)) }
func (s serviceFlags) Set(value string) error {
	name, origin, ok := strings.Cut(value, "=")
	if !ok || name == "" || origin == "" {
		return fmt.Errorf("expected name=http://host:port")
	}
	s[name] = origin
	return nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "enroll":
		flags := flag.NewFlagSet("enroll", flag.ExitOnError)
		gateway := flags.String("gateway", "https://network.neon-dev.space", "Neon gateway")
		token := flags.String("token", "", "one-time enrollment token")
		path := flags.String("config", agent.DefaultConfigPath(), "configuration path")
		services := serviceFlags{}
		flags.Var(services, "service", "service mapping, repeatable")
		_ = flags.Parse(os.Args[2:])
		if *token == "" || len(services) == 0 {
			flags.Usage()
			os.Exit(2)
		}
		if err := agent.Enroll(context.Background(), *gateway, *token, *path, services); err != nil {
			logger.Error("enrollment failed", "error", err)
			os.Exit(1)
		}
		logger.Info("tunnel enrolled", "config", *path, "services", len(services))
	case "run":
		flags := flag.NewFlagSet("run", flag.ExitOnError)
		path := flags.String("config", agent.DefaultConfigPath(), "configuration path")
		_ = flags.Parse(os.Args[2:])
		cfg, err := agent.LoadConfig(*path)
		if err != nil {
			logger.Error("configuration failed", "error", err)
			os.Exit(1)
		}
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()
		if err := agent.Run(ctx, cfg, logger); err != nil && ctx.Err() == nil {
			logger.Error("tunnel stopped", "error", err)
			os.Exit(1)
		}
	case "version":
		fmt.Println("neon-tunnel dev")
	default:
		usage()
		os.Exit(2)
	}
}
func usage() { fmt.Fprintln(os.Stderr, "Usage: neon-tunnel enroll|run|version") }
