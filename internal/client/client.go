// Package client is a thin HTTP client for the Vipps MobilePay management and
// reporting APIs.
//
// Auth: POST /accesstoken/get with the client_id, client_secret and
// Ocp-Apim-Subscription-Key headers yields a short-lived bearer token. Every
// API call then sends Authorization: Bearer <token>, the subscription key, and
// the Merchant-Serial-Number. See https://developer.vippsmobilepay.com/docs/APIs/access-token-api/.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the production host.
	DefaultBaseURL = "https://api.vipps.no"
	// TestBaseURL is the test/MT host.
	TestBaseURL = "https://apitest.vipps.no"

	systemName    = "happenings-vippsmobilepay-cli"
	systemVersion = "1.0.0"

	defaultTimeout = 30 * time.Second
	expirySkew     = 60 * time.Second
)

// Token is an access token plus its absolute expiry.
type Token struct {
	AccessToken string
	Expiry      time.Time
}

// Valid reports whether the token is present and not within the refresh skew.
func (t Token) Valid() bool {
	return t.AccessToken != "" && time.Now().Add(expirySkew).Before(t.Expiry)
}

// Client talks to the Vipps MobilePay APIs, managing the access token.
type Client struct {
	baseURL         string
	clientID        string
	clientSecret    string
	subscriptionKey string
	merchantSerial  string
	token           Token
	onRefresh       func(Token)
	httpClient      *http.Client
}

// Option configures a Client.
type Option func(*Client)

func WithBaseURL(u string) Option {
	return func(c *Client) {
		if u != "" {
			c.baseURL = strings.TrimRight(u, "/")
		}
	}
}

// WithCredentials sets the client id/secret and subscription key.
func WithCredentials(id, secret, subscriptionKey string) Option {
	return func(c *Client) {
		c.clientID, c.clientSecret, c.subscriptionKey = id, secret, subscriptionKey
	}
}

// WithMerchantSerial sets the Merchant-Serial-Number sent on API calls.
func WithMerchantSerial(msn string) Option {
	return func(c *Client) { c.merchantSerial = msn }
}

// WithToken seeds a cached bearer token.
func WithToken(t Token) Option { return func(c *Client) { c.token = t } }

// WithOnRefresh registers a callback invoked when a new token is minted.
func WithOnRefresh(fn func(Token)) Option { return func(c *Client) { c.onRefresh = fn } }

// WithHTTPClient injects a custom *http.Client.
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) {
		if h != nil {
			c.httpClient = h
		}
	}
}

// New builds a Client.
func New(opts ...Option) *Client {
	c := &Client{
		baseURL:    DefaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) BaseURL() string { return c.baseURL }

// Token returns the current cached token.
func (c *Client) Token() Token { return c.token }

// Authenticate forces an access-token mint, used to verify credentials.
func (c *Client) Authenticate(ctx context.Context) error { return c.ensureToken(ctx) }

// APIError is returned for non-2xx responses.
type APIError struct {
	StatusCode int
	Message    string
	Body       json.RawMessage
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("vipps: %d %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("vipps: HTTP %d", e.StatusCode)
}

func (c *Client) setSystemHeaders(h http.Header) {
	h.Set("Vipps-System-Name", systemName)
	h.Set("Vipps-System-Version", systemVersion)
	h.Set("Vipps-System-Plugin-Name", systemName)
	h.Set("Vipps-System-Plugin-Version", systemVersion)
}

// ensureToken mints a new access token when the cached one is missing/expiring.
func (c *Client) ensureToken(ctx context.Context) error {
	if c.token.Valid() {
		return nil
	}
	if c.clientID == "" || c.clientSecret == "" || c.subscriptionKey == "" {
		return fmt.Errorf("not authenticated: run 'vipps login' (need client id, secret and subscription key)")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/accesstoken/get", nil)
	if err != nil {
		return err
	}
	req.Header.Set("client_id", c.clientID)
	req.Header.Set("client_secret", c.clientSecret)
	req.Header.Set("Ocp-Apim-Subscription-Key", c.subscriptionKey)
	if c.merchantSerial != "" {
		req.Header.Set("Merchant-Serial-Number", c.merchantSerial)
	}
	c.setSystemHeaders(req.Header)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return &APIError{StatusCode: resp.StatusCode, Message: extractMessage(data), Body: json.RawMessage(data)}
	}

	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   string `json:"expires_in"`
	}
	if err := json.Unmarshal(data, &tr); err != nil {
		return fmt.Errorf("decode token: %w", err)
	}
	secs, _ := strconv.Atoi(strings.TrimSpace(tr.ExpiresIn))
	if secs <= 0 {
		secs = 3600
	}
	c.token = Token{AccessToken: tr.AccessToken, Expiry: time.Now().Add(time.Duration(secs) * time.Second)}
	if c.onRefresh != nil {
		c.onRefresh(c.token)
	}
	return nil
}

// Do performs an authenticated request and returns the raw JSON body.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any) (json.RawMessage, error) {
	if err := c.ensureToken(ctx); err != nil {
		return nil, err
	}

	reqBody, err := encodeBody(body)
	if err != nil {
		return nil, err
	}

	endpoint := c.resolveURL(path)
	if len(query) > 0 {
		sep := "?"
		if strings.Contains(endpoint, "?") {
			sep = "&"
		}
		endpoint += sep + query.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), endpoint, reqBody)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token.AccessToken)
	req.Header.Set("Ocp-Apim-Subscription-Key", c.subscriptionKey)
	if c.merchantSerial != "" {
		req.Header.Set("Merchant-Serial-Number", c.merchantSerial)
	}
	c.setSystemHeaders(req.Header)
	req.Header.Set("Accept", "application/json")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", req.Method, path, err)
	}
	defer resp.Body.Close() //nolint:errcheck

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, &APIError{StatusCode: resp.StatusCode, Message: extractMessage(data), Body: json.RawMessage(data)}
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return json.RawMessage("null"), nil
	}
	return json.RawMessage(data), nil
}

func (c *Client) resolveURL(p string) string {
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") {
		return p
	}
	if p != "" && !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return c.baseURL + p
}

func encodeBody(body any) (io.Reader, error) {
	switch b := body.(type) {
	case nil:
		return nil, nil
	case []byte:
		if len(b) == 0 {
			return nil, nil
		}
		return bytes.NewReader(b), nil
	case json.RawMessage:
		if len(b) == 0 {
			return nil, nil
		}
		return bytes.NewReader(b), nil
	default:
		raw, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request body: %w", err)
		}
		return bytes.NewReader(raw), nil
	}
}

func extractMessage(data []byte) string {
	var env struct {
		Title            string `json:"title"`
		Detail           string `json:"detail"`
		Message          string `json:"message"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(data, &env); err == nil {
		for _, s := range []string{env.Detail, env.Title, env.Message, env.ErrorDescription, env.Error} {
			if s != "" {
				return s
			}
		}
	}
	return ""
}
