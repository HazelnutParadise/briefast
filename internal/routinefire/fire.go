// Package routinefire starts a Claude Code routine through its /fire API once
// the day's brief is first published, passing the brief as the run's text.
package routinefire

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/HazelnutParadise/briefast/internal/report"
)

const (
	// MaxTextChars is the /fire API's limit on the text field. It is counted
	// in UTF-16 code units, which is never less than the rune count, so the
	// limit holds whichever way the API counts characters.
	MaxTextChars = 65536

	envURL   = "CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_URL"
	envToken = "CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_TOKEN"

	anthropicVersion = "2026-10-21"
	anthropicBeta    = "experimental-cc-routine-2026-04-01"

	requestTimeout = 30 * time.Second
	retryDelay     = 10 * time.Second
	// default429Wait applies when a 429 carries no usable Retry-After.
	default429Wait = time.Minute
	// max429Wait bounds how long a 429 may hold the one retry. The routine
	// has its own fallback run, so a longer wait would only fire after it.
	max429Wait = 15 * time.Minute
)

// Config names the routine to fire. Both fields must be set for firing to
// happen; the token is a secret and is never logged.
type Config struct {
	URL   string
	Token string
}

// ConfigFromEnv reads CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_URL and CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_TOKEN.
func ConfigFromEnv() Config {
	return Config{URL: strings.TrimSpace(os.Getenv(envURL)), Token: strings.TrimSpace(os.Getenv(envToken))}
}

// Enabled reports whether both are set and the URL is https, so the token is
// never sent in cleartext.
func (c Config) Enabled() bool {
	if c.URL == "" || c.Token == "" {
		return false
	}
	u, err := url.Parse(c.URL)
	return err == nil && u.Scheme == "https" && u.Host != ""
}

// Logger records the outcome of one fire: action is routine_fire_ok or
// routine_fire_failed, detail never contains the token.
type Logger func(ctx context.Context, action, date, detail string)

// Client fires the configured routine.
type Client struct {
	cfg   Config
	http  *http.Client
	log   Logger
	sleep func(context.Context, time.Duration) error
}

// New returns a client, or nil when cfg is not enabled.
func New(cfg Config, log Logger) *Client {
	if !cfg.Enabled() {
		return nil
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: requestTimeout}, log: log, sleep: sleepContext}
}

// Published fires the routine for r in the background. It never blocks the
// caller and never reports failure to it; the outcome goes to the logger.
func (c *Client) Published(r report.Report) {
	if c == nil {
		return
	}
	go c.Fire(context.Background(), r)
}

// Fire sends one /fire request and retries at most once: after a network
// error or a 5xx, and after a 429 once its Retry-After has passed. Other 4xx
// responses are logged and not retried. The API has no idempotency key, so a
// retry after a lost response can start a second run.
func (c *Client) Fire(ctx context.Context, r report.Report) {
	body, err := json.Marshal(map[string]string{"text": Text(r)})
	if err != nil {
		c.record(ctx, "routine_fire_failed", r.Date, "encode body: "+err.Error())
		return
	}
	var detail string
	for attempt := 1; attempt <= 2; attempt++ {
		status, retryAfter, respBody, err := c.send(ctx, body)
		switch {
		case err != nil:
			detail = fmt.Sprintf("attempt %d: %v", attempt, err)
			if attempt == 2 || c.sleep(ctx, retryDelay) != nil {
				c.record(ctx, "routine_fire_failed", r.Date, detail)
				return
			}
		case status >= 200 && status < 300:
			c.record(ctx, "routine_fire_ok", r.Date, fmt.Sprintf("attempt %d: HTTP %d %s", attempt, status, sessionURL(respBody)))
			return
		case status == http.StatusTooManyRequests:
			detail = fmt.Sprintf("attempt %d: HTTP 429 %s", attempt, snippet(respBody))
			wait := default429Wait
			if retryAfter.ok {
				wait = retryAfter.wait
			}
			if attempt == 2 || wait > max429Wait {
				c.record(ctx, "routine_fire_failed", r.Date, fmt.Sprintf("%s; retry-after %s", detail, wait))
				return
			}
			if c.sleep(ctx, wait) != nil {
				c.record(ctx, "routine_fire_failed", r.Date, detail)
				return
			}
		case status >= 500:
			detail = fmt.Sprintf("attempt %d: HTTP %d %s", attempt, status, snippet(respBody))
			if attempt == 2 || c.sleep(ctx, retryDelay) != nil {
				c.record(ctx, "routine_fire_failed", r.Date, detail)
				return
			}
		default:
			c.record(ctx, "routine_fire_failed", r.Date, fmt.Sprintf("attempt %d: HTTP %d %s", attempt, status, snippet(respBody)))
			return
		}
	}
}

type retryAfter struct {
	wait time.Duration
	ok   bool
}

func (c *Client) send(ctx context.Context, body []byte) (int, retryAfter, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.URL, bytes.NewReader(body))
	if err != nil {
		return 0, retryAfter{}, nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("anthropic-version", anthropicVersion)
	req.Header.Set("anthropic-beta", anthropicBeta)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		// Drop the URL so the routine id stays out of the logs as well; the
		// error never carries the header, so the token stays out too.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return 0, retryAfter{}, nil, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	wait, ok := parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
	return resp.StatusCode, retryAfter{wait, ok}, respBody, nil
}

func (c *Client) record(ctx context.Context, action, date, detail string) {
	if c.log != nil {
		c.log(ctx, action, date, detail)
	}
}

// parseRetryAfter returns the wait a Retry-After header asks for, and false
// when the header is absent or unreadable. A wait longer than max429Wait is
// returned as just over the cap, so a huge value cannot overflow.
func parseRetryAfter(value string, now time.Time) (time.Duration, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseInt(value, 10, 64); err == nil {
		if seconds < 0 {
			return 0, false
		}
		if seconds > int64(max429Wait/time.Second) {
			return max429Wait + time.Second, true
		}
		return time.Duration(seconds) * time.Second, true
	}
	if at, err := http.ParseTime(value); err == nil {
		if !at.After(now) {
			return 0, true
		}
		if wait := at.Sub(now); wait <= max429Wait {
			return wait, true
		}
		return max429Wait + time.Second, true
	}
	return 0, false
}

func sessionURL(body []byte) string {
	var resp struct {
		URL string `json:"claude_code_session_url"`
	}
	if json.Unmarshal(body, &resp) == nil && resp.URL != "" {
		return resp.URL
	}
	return ""
}

func snippet(body []byte) string {
	text := strings.Join(strings.Fields(string(body)), " ")
	if runes := []rune(text); len(runes) > 300 {
		text = string(runes[:300])
	}
	return text
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
