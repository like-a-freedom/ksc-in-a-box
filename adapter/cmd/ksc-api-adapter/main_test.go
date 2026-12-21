package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestCommandUsageAndInvalidArguments(t *testing.T) {
	const canary = "cli-secret-canary"
	t.Setenv("KSC_API_ADAPTER_CONFIG", canary)
	for _, tc := range []struct {
		name string
		args []string
		help string
	}{
		{name: "top level help", args: []string{"--help"}, help: "healthcheck"},
		{name: "init usage", args: []string{"init", "-h"}, help: "-password-file"},
		{name: "serve usage", args: []string{"serve", "--help"}, help: "-debug"},
		{name: "probe usage", args: []string{"healthcheck", "--help"}, help: "-config"},
		{name: "no command"},
		{name: "unknown command", args: []string{canary}},
		{name: "bad boolean", args: []string{"serve", "--debug=" + canary}},
		{name: "unknown init flag", args: []string{"init", "--" + canary}},
		{name: "unknown healthcheck flag", args: []string{"healthcheck", "--" + canary}},
		{name: "argument after flags", args: []string{"serve", "--debug", canary}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			err := runCommand(t.Context(), tc.args, &output)
			if strings.Contains(output.String(), canary) || (err != nil && strings.Contains(err.Error(), canary)) {
				t.Fatal("command echoed an argument or environment value")
			}
			if tc.help == "" {
				if err == nil || output.Len() != 0 {
					t.Error("invalid command must return one error without printing it")
				}
				return
			}
			if err != nil || !strings.Contains(output.String(), tc.help) {
				t.Errorf("help failed, expected %q, got %q with error %v", tc.help, output.String(), err)
			}
		})
	}
}

func TestRuntimeConfigPrecedence(t *testing.T) {
	for _, tc := range []struct {
		name, env, legacy, want string
		args                    []string
	}{
		{name: "default", want: "./adapter/config.json"},
		{name: "legacy", legacy: "old", want: "old"},
		{name: "environment", legacy: "old", env: "config-from-env", want: "config-from-env"},
		{name: "explicit", env: "config-from-env", args: []string{"--config", "config-from-flag"}, want: "config-from-flag"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("KSC_ADAPTER_CONFIG", tc.legacy)
			t.Setenv("KSC_API_ADAPTER_CONFIG", tc.env)
			for _, command := range []string{"serve", "healthcheck"} {
				options, err := parseOptions(tc.args, command, io.Discard)
				if err != nil || options.path != tc.want {
					t.Errorf("%s config = %q, %v, want %q", command, options.path, err, tc.want)
				}
			}
		})
	}
}

func TestCommandReportsUsageWriteError(t *testing.T) {
	reader, writer := io.Pipe()
	defer func() {
		if err := writer.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--help"}, {"serve", "--help"}} {
		if err := runCommand(t.Context(), args, writer); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("%s: lost usage error %v", args, err)
		}
	}
}
