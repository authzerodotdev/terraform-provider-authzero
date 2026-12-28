package api

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	DefaultURL = "https://console.authzero.dev"

	versionPath    = resourcePath + "/v1"
	requestTimeout = 30 * time.Second
	maxAnswer      = 4 << 20
	maxAttempts    = 5
	longestWait    = time.Minute
)

type Config struct {
	URL       string
	ClientID  string
	Key       Key
	Transport http.RoundTripper
	Now       func() time.Time
	Sleep     func(context.Context, time.Duration) error
	UserAgent string
}

type Client struct {
	base      string
	clientID  string
	key       Key
	binding   Key
	http      *http.Client
	now       func() time.Time
	sleep     func(context.Context, time.Duration) error
	userAgent string

	mu     sync.Mutex
	server *authorizationServer
	token  accessToken
}

func New(cfg Config) (*Client, error) {
	base, err := baseURL(cfg.URL)
	if err != nil {
		return nil, err
	}
	if cfg.ClientID == "" || cfg.Key.signer == nil {
		return nil, errors.New("the ID of the service client and its private key are needed")
	}
	fresh, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	binding, err := newKey(fresh, "")
	if err != nil {
		return nil, err
	}
	return &Client{
		base: base, clientID: cfg.ClientID, key: cfg.Key, binding: binding, now: cfg.Now, sleep: cfg.Sleep, userAgent: cfg.UserAgent,
		http: &http.Client{
			Transport: cfg.Transport, Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func baseURL(s string) (string, error) {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("%q is not the address of a console, such as %s", s, DefaultURL)
	}
	return "https://" + strings.TrimSuffix(strings.ToLower(u.Host), ":443"), nil
}

type answer struct {
	status int
	header http.Header
	body   []byte
}

func (c *Client) send(ctx context.Context, build func() (*http.Request, error)) (answer, error) {
	for attempt := 1; ; attempt++ {
		r, err := build()
		if err != nil {
			return answer{}, err
		}
		res, err := c.once(r)
		if err != nil || res.status != http.StatusTooManyRequests {
			return res, err
		}
		wait, known := c.retryAfter(res.header.Get("Retry-After"))
		switch {
		case !known:
			return res, errors.New("AuthZero limits the number of requests. Try again later")
		case wait > longestWait:
			return res, fmt.Errorf("AuthZero limits how often this is possible. Try again in %s. %w", wait.Round(time.Minute), problem(res.status, res.body))
		case attempt == maxAttempts:
			return res, fmt.Errorf("AuthZero still limits the number of requests after %d attempts. Try again later, or use a smaller -parallelism", maxAttempts)
		}
		if err := c.sleep(ctx, wait); err != nil {
			return res, err
		}
	}
}

func (c *Client) once(r *http.Request) (answer, error) {
	r.Header.Set("User-Agent", c.userAgent)
	r.Header.Set("Accept", "application/json")
	res, err := c.http.Do(r)
	if err != nil {
		return answer{}, fmt.Errorf("AuthZero is not reachable: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
	if err != nil {
		return answer{}, fmt.Errorf("the answer of AuthZero broke off: %w", err)
	}
	if len(body) > maxAnswer {
		return answer{}, errors.New("the answer of AuthZero is too long")
	}
	return answer{res.StatusCode, res.Header, body}, nil
}

func (c *Client) retryAfter(v string) (time.Duration, bool) {
	if seconds, err := strconv.Atoi(v); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second, true
	}
	if at, err := http.ParseTime(v); err == nil {
		return max(at.Sub(c.now()), 0), true
	}
	return 0, false
}

type option func(http.Header)

func (c *Client) call(ctx context.Context, method, path string, in, out any, options ...option) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	res, err := c.authorized(ctx, method, c.base+versionPath+path, body, options)
	if err != nil {
		return err
	}
	if res.status < 200 || res.status > 299 {
		return problem(res.status, res.body)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(res.body, out); err != nil {
		return errors.New("the answer of AuthZero is not the expected JSON")
	}
	return nil
}

func (c *Client) authorized(ctx context.Context, method, address string, body []byte, options []option) (answer, error) {
	refused := ""
	for {
		token, err := c.access(ctx, refused)
		if err != nil {
			return answer{}, err
		}
		res, err := c.send(ctx, func() (*http.Request, error) {
			r, err := c.request(ctx, method, address, token, body)
			if err != nil {
				return nil, err
			}
			for _, set := range options {
				set(r.Header)
			}
			return r, nil
		})
		if err != nil || res.status != http.StatusUnauthorized || refused != "" {
			return res, err
		}
		refused = token
	}
}

func (c *Client) request(ctx context.Context, method, address, token string, body []byte) (*http.Request, error) {
	proof, err := c.proof(method, address, token)
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Authorization", "DPoP "+token)
	r.Header.Set("DPoP", proof)
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return r, nil
}
