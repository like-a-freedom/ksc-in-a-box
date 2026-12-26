package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/audit"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/config"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/httpapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func runServe(ctx context.Context, args []string, stderr io.Writer) (resultErr error) {
	if ctx == nil {
		return errors.New("serve requires a context")
	}
	options, err := parseOptions(args, "serve", stderr)
	if err != nil {
		return err
	}
	cfg, err := config.Load(ctx, options.path)
	if err != nil {
		return err
	}
	logger := serviceLogger(stderr, options.debug)
	limits := cfg.Limits.Effective()
	client, operatorToken, keyPair, err := loadService(ctx, cfg, limits.Client)
	if err != nil {
		return err
	}
	defer func() {
		cleanupCtx, trace := telemetry.Start(context.WithoutCancel(ctx), logger)
		if err := client.Close(cleanupCtx); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close KSC client: %w", err))
		}
		logger.InfoContext(cleanupCtx, "service_stopped", "failed", resultErr != nil, "trace_id", trace.TraceID(), "request_id", trace.RequestID, "cleanup", trace.Cleanup, "rpc_count", trace.RPCs)
	}()
	policy, err := cfg.Policy.ToCapabilityPolicy(cfg.TargetGeneration)
	if err != nil {
		return fmt.Errorf("load capability policy: %w", err)
	}
	var auditSink *audit.FileSink
	var auditFunc func(context.Context, adapter.AuditEvent) error
	if cfg.AuditLogFile != "" {
		auditSink, err = audit.OpenFileSink(cfg.AuditLogFile)
		if err != nil {
			return fmt.Errorf("open audit log: %w", err)
		}
		defer func() {
			if cerr := auditSink.Close(); cerr != nil {
				resultErr = errors.Join(resultErr, fmt.Errorf("close audit log: %w", cerr))
			}
		}()
		auditFunc = func(actx context.Context, ev adapter.AuditEvent) error {
			refs := make([]string, len(ev.TargetRefs))
			copy(refs, ev.TargetRefs)
			return auditSink.Write(actx, audit.Record{
				Time:           ev.Time,
				RequestID:      ev.RequestID,
				TraceID:        ev.TraceID,
				OperationID:    string(ev.OperationID),
				Impact:         string(ev.Impact),
				KSCAccount:     ev.KSCAccount,
				CallerIdentity: ev.CallerIdentity,
				TargetRefs:     refs,
				Outcome:        string(ev.Outcome),
				Guarantee:      string(ev.Guarantee),
				HTTPStatus:     ev.HTTPStatus,
				ErrorCode:      string(ev.ErrorCode),
			})
		}
	}
	handler, err := httpapi.NewHandler(httpapi.HandlerConfig{
		Client: client, BearerToken: operatorToken, MaxInFlight: 1, MaxQueue: limits.MaxQueue,
		Policy: policy, AuditSink: auditFunc, KSCAccount: cfg.KSC.Account,
		AsyncActionMaxWait: limits.AsyncActionMaxWait, CleanupTimeout: limits.Client.CleanupTimeout,
		Logger: logger,
	})
	if err != nil {
		return fmt.Errorf("create HTTP handler: %w", err)
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", cfg.Listen)
	if err != nil {
		return errors.New("could not listen on configured address")
	}
	tlsListener := tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{keyPair}, MinVersion: tls.VersionTLS12})
	return serveHTTPS(ctx, tlsListener, handler, limits, logger)
}

func serveHTTPS(ctx context.Context, listener net.Listener, handler *httpapi.Handler, limits config.RuntimeLimits, logger *slog.Logger) error {
	// Per-request write deadlines are set via http.ResponseController inside httpapi.
	server := &http.Server{
		Handler: handler, ReadHeaderTimeout: limits.ServerReadHeaderTimeout,
		ReadTimeout: limits.ServerReadTimeout,
		IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20,
		ErrorLog: log.New(serverErrorWriter{logger: logger}, "", 0),
	}
	// Serve closes the listener on every return path. Always join it and drain
	// existing connections, including after an unexpected accept failure.
	var serveErr error
	done := make(chan struct{})
	go func() { defer close(done); serveErr = server.Serve(listener) }()
	logger.InfoContext(ctx, "service_started")
	select {
	case <-ctx.Done():
	case <-done:
	}
	handler.SetReady(false)
	logger.InfoContext(ctx, "service_draining")
	drainCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), limits.ShutdownTimeout-limits.Client.CleanupTimeout)
	defer cancel()
	drainErr := server.Shutdown(drainCtx)
	if drainErr != nil {
		drainErr = errors.Join(fmt.Errorf("drain HTTPS server: %w", drainErr), server.Close())
	}
	<-done
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return errors.Join(errors.New("HTTPS server stopped unexpectedly"), drainErr)
	}
	return drainErr
}

func serviceLogger(output io.Writer, debug bool) *slog.Logger {
	if output == nil {
		output = io.Discard
	}
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
				a.Value = slog.TimeValue(a.Value.Time().UTC())
			}
			return a
		},
	}))
}

type serverErrorWriter struct{ logger *slog.Logger }

var _ io.Writer = serverErrorWriter{}

// net/http errors can contain peer addresses, malformed input or stack traces.
func (w serverErrorWriter) Write(raw []byte) (int, error) {
	w.logger.Warn("https_server_error")
	return len(raw), nil
}
