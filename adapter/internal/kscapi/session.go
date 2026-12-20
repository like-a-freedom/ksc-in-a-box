package kscapi

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func (c *Client) sessionNeedsCredentials() bool {
	if c.sessionID == "" {
		return true
	}
	now := c.cfg.Now()
	return now.Sub(c.lastUsedAt) >= c.cfg.IdleLimit || now.Sub(c.createdAt) >= c.cfg.MaxSessionAge
}

func (c *Client) credentials(ctx context.Context) (string, string, error) {
	account, password, err := c.cfg.Credentials(ctx)
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(account) == "" || password == "" || !utf8.ValidString(account) || !utf8.ValidString(password) {
		return "", "", ErrInvalidTransportCfg
	}
	if c.account != "" && account != c.account {
		return "", "", ErrAccountChanged
	}
	// Bind before StartSession. A transient failure or MFA challenge must
	// never let a subsequent operation switch to a different principal.
	c.account = account
	return account, password, nil
}

func (c *Client) ensureSession(ctx context.Context, budget *Budget, traceID [16]byte) error {
	if !c.sessionNeedsCredentials() {
		return nil
	}
	// Even the first challenge can hand ownership of a provisional session to us.
	if !budget.CanAcquire() {
		return transportErr(MethodStartSession, "budget", false, ErrBudgetExceeded)
	}
	account, password, err := c.credentials(ctx)
	if err != nil {
		return transportErr(MethodStartSession, "credentials", false, err)
	}
	if c.sessionID != "" {
		// An ordinary rotation must leave room for a later accessor release.
		err := c.endSession(ctx, budget, traceID, c.sessionID, false)
		if err != nil && transportAuthKind(err) != AuthSessionExpired {
			if !errors.Is(err, ErrBudgetExceeded) {
				c.discardSession()
				var failure *TransportError
				if errors.As(err, &failure) {
					failure.CleanupErr = failure.Err
				}
			}
			return err
		}
		c.clearSession()
	}
	encode := base64.StdEncoding.EncodeToString
	auth := `KSCBasic user="` + encode([]byte(account)) + `", pass="` + encode([]byte(password)) + `", internal="1"`
	result, err := c.doRPC(ctx, budget, traceID, rpcRequest{method: MethodStartSession, payload: struct{}{}, authorization: auth, phase: "start_session"})
	if err != nil {
		if result.sessionID == "" {
			c.transport.CloseIdleConnections()
			c.passwordReject = transportAuthKind(err) == AuthPasswordRejected
			return err
		}
		provisional := result.sessionID
		if transportAuthKind(err) != AuthMFARequired || c.cfg.TOTP == nil || challengeType(result.challenge) != "totp" || ctx.Err() != nil {
			return c.abortProvisionalSession(ctx, budget, traceID, provisional, err, ctx.Err())
		}
		code, codeErr := c.cfg.TOTP(ctx)
		if codeErr == nil && !validTOTP(code) {
			codeErr = ErrInvalidMFAResponse
		}
		if codeErr != nil {
			return c.abortProvisionalSession(ctx, budget, traceID, provisional, err, codeErr)
		}
		result, err = c.doRPC(ctx, budget, traceID, rpcRequest{
			method: MethodStartSession, payload: struct{}{}, sessionID: provisional,
			authorization: `KSCMFA totp="` + code + `"`, phase: "mfa",
		})
		if err != nil {
			return c.abortProvisionalSession(ctx, budget, traceID, provisional, err, nil)
		}
	}
	c.sessionID = result.sessionID
	c.createdAt = c.cfg.Now()
	c.lastUsedAt = c.createdAt
	return nil
}

var ErrInvalidMFAResponse = errors.New("kscapi: invalid one-time code response")

func challengeType(challenge string) string {
	scheme, params, ok := strings.Cut(strings.TrimSpace(challenge), " ")
	if !ok || !strings.EqualFold(scheme, "KSCMFA") {
		return ""
	}
	factor := ""
	seenLength := false
	for entry := range strings.SplitSeq(params, ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(entry), "=")
		if !ok {
			return ""
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "type":
			if factor != "" {
				return ""
			}
			switch strings.TrimSpace(value) {
			case `"totp"`:
				factor = "totp"
			case `"totpreg"`:
				factor = "totpreg"
			default:
				return ""
			}

		case "lengthhint":
			// The UI hint never authorizes a factor. Repeated parameters
			// make the challenge ambiguous, even if the types agree.
			if seenLength {
				return ""
			}
			seenLength = true
		default:
			return ""
		}
	}
	return factor
}

func validTOTP(code string) bool {
	if len(code) == 0 || len(code) > 12 {
		return false
	}
	for _, char := range code {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func (c *Client) abortProvisionalSession(ctx context.Context, budget *Budget, traceID [16]byte, sessionID string, authErr, callbackErr error) error {
	cleanupCtx, cancel := c.cleanupContext(ctx)
	cleanupErr := c.endSession(cleanupCtx, budget, traceID, sessionID, true)
	cancel()
	c.transport.CloseIdleConnections()
	var transportErr *TransportError
	if errors.As(authErr, &transportErr) {
		transportErr.Err = errors.Join(transportErr.Err, callbackErr)
		transportErr.CleanupErr = cleanupErr
		return transportErr
	}
	return errors.Join(authErr, callbackErr, cleanupErr)
}

func (c *Client) endSession(ctx context.Context, budget *Budget, traceID [16]byte, sessionID string, useReserve bool) error {
	if sessionID == "" {
		return nil
	}
	_, err := c.doRPC(ctx, budget, traceID, rpcRequest{
		method: MethodEndSession, payload: struct{}{}, sessionID: sessionID,
		phase: "end_session", replayUnsafe: true, reserve: useReserve,
	})
	return err
}

func (c *Client) clearSession() {
	c.sessionID = ""
	c.createdAt = time.Time{}
	c.lastUsedAt = time.Time{}
}

func (c *Client) discardSession() {
	c.clearSession()
	c.transport.CloseIdleConnections()
}
