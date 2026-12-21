package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := runCommand(ctx, os.Args[1:], os.Stderr)
	cancel()
	if err != nil {
		if _, printErr := fmt.Fprintln(os.Stderr, err); printErr != nil {
			os.Exit(1)
		}
		os.Exit(1)
	}
}

func runCommand(ctx context.Context, args []string, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New("expected one of: init, serve, healthcheck")
	}
	if stderr == nil {
		stderr = io.Discard
	}
	var err error
	switch args[0] {
	case "-h", "--help":
		_, err = fmt.Fprintln(stderr, "Usage: ksc-api-adapter <init|serve|healthcheck> [options]")
	case "init":
		err = runInit(ctx, args[1:], stderr)
	case "healthcheck":
		err = runHealthcheck(ctx, args[1:], stderr)
	case "serve":
		err = runServe(ctx, args[1:], stderr)
	default:
		return errors.New("unknown command, expected init, serve or healthcheck")
	}
	if errors.Is(err, flag.ErrHelp) {
		return nil
	}
	return err
}

// flag normally prints untrusted argument names and values on parse errors.
// Only explicitly requested usage may reach the caller's diagnostic writer.
func parseFlags(flags *flag.FlagSet, args []string, output io.Writer) error {
	var diagnostics strings.Builder
	flags.SetOutput(&diagnostics)
	err := flags.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		if _, writeErr := io.WriteString(output, diagnostics.String()); writeErr != nil {
			return fmt.Errorf("write command help: %w", writeErr)
		}
		return flag.ErrHelp
	}
	if err != nil {
		return fmt.Errorf("invalid %s options, see %s --help", flags.Name(), flags.Name())
	}
	return nil
}

type runtimeOptions struct {
	path  string
	debug bool
}

func parseOptions(args []string, command string, output io.Writer) (runtimeOptions, error) {
	var options runtimeOptions
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.StringVar(&options.path, "config", "./adapter/config.json", "configuration file (overrides KSC_API_ADAPTER_CONFIG)")
	if path := os.Getenv("KSC_API_ADAPTER_CONFIG"); path != "" {
		options.path = path
	} else if path := os.Getenv("KSC_ADAPTER_CONFIG"); path != "" {
		options.path = path
	}
	if command == "serve" {
		flags.BoolVar(&options.debug, "debug", false, "log sanitized KSC RPC timings")
	}
	if err := parseFlags(flags, args, output); err != nil {
		return runtimeOptions{}, err
	}
	if flags.NArg() != 0 || strings.TrimSpace(options.path) == "" {
		return runtimeOptions{}, fmt.Errorf("%s requires a valid --config path", command)
	}
	return options, nil
}
