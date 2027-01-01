package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	resourcePath  = "/api"
	scope         = "op:manage"
	assertionType = "urn:ietf:params:oauth:client-assertion-type:jwt-bearer"
	assertionLife = time.Minute
	renewBefore   = 30 * time.Second
)

type accessToken struct {
	value string
	until time.Time
}

type proofClaims struct {
	Method    string `json:"htm"`
	URL       string `json:"htu"`
	ID        string `json:"jti"`
	IssuedAt  int64  `json:"iat"`
	TokenHash string `json:"ath,omitempty"`
}

type assertionClaims struct {
	Issuer    string `json:"iss"`
	Subject   string `json:"sub"`
	Audience  string `json:"aud"`
	ID        string `json:"jti"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

func (c *Caller) proof(method, address, token string) (string, error) {
	endpoint, _, _ := strings.Cut(address, "?")
	claims := proofClaims{Method: method, URL: endpoint, ID: rand.Text(), IssuedAt: c.now().Unix()}
	if token != "" {
		sum := sha256.Sum256([]byte(token))
		claims.TokenHash = base64.RawURLEncoding.EncodeToString(sum[:])
	}
	return c.binding.sign("dpop+jwt", true, claims)
}

func (c *Caller) access(ctx context.Context, refused string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.token.value != "" && c.token.value != refused && c.now().Before(c.token.until) {
		return c.token.value, nil
	}
	if c.server == nil {
		found, err := c.discover(ctx)
		if err != nil {
			return "", err
		}
		c.server = found
	}
	var err error
	c.token, err = c.signIn(ctx)
	return c.token.value, err
}

type authorizationServer struct {
	Issuer        string `json:"issuer"`
	TokenEndpoint string `json:"token_endpoint"`
}

func (c *Caller) discover(ctx context.Context) (*authorizationServer, error) {
	var resource struct {
		Resource string   `json:"resource"`
		Servers  []string `json:"authorization_servers"`
	}
	if err := c.document(ctx, c.base+"/.well-known/oauth-protected-resource"+resourcePath, &resource); err != nil {
		return nil, err
	}
	if resource.Resource != c.base+resourcePath || len(resource.Servers) == 0 {
		return nil, fmt.Errorf("%s does not describe the management API of AuthZero. Check the url of the provider", c.base)
	}
	issuer, err := url.Parse(resource.Servers[0])
	if err != nil || issuer.Scheme != "https" || issuer.Host == "" {
		return nil, fmt.Errorf("%s names an authorization server without https", c.base)
	}
	var server authorizationServer
	if err := c.document(ctx, "https://"+issuer.Host+"/.well-known/oauth-authorization-server"+strings.TrimSuffix(issuer.EscapedPath(), "/"), &server); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(server.TokenEndpoint)
	if server.Issuer != resource.Servers[0] || err != nil || endpoint.Scheme != "https" || endpoint.Host == "" {
		return nil, fmt.Errorf("the metadata of the authorization server %s does not fit its name", resource.Servers[0])
	}
	return &server, nil
}

func (c *Caller) document(ctx context.Context, address string, into any) error {
	res, err := c.send(ctx, func() (*http.Request, error) {
		return http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	})
	if err != nil {
		return err
	}
	if res.status != http.StatusOK || json.Unmarshal(res.body, into) != nil {
		return fmt.Errorf("%s answered %d and not with the expected document. Check the url of the provider", address, res.status)
	}
	return nil
}

func (c *Caller) signIn(ctx context.Context) (accessToken, error) {
	res, err := c.send(ctx, func() (*http.Request, error) { return c.tokenRequest(ctx) })
	if err != nil {
		return accessToken{}, err
	}
	if res.status != http.StatusOK {
		return accessToken{}, c.refusedSignIn(res)
	}
	var answer struct {
		Token     string `json:"access_token"`
		Type      string `json:"token_type"`
		ExpiresIn int64  `json:"expires_in"`
	}
	if json.Unmarshal(res.body, &answer) != nil || answer.Token == "" || !strings.EqualFold(answer.Type, "DPoP") {
		return accessToken{}, errors.New("AuthZero did not answer with a token that is bound to a key")
	}
	return accessToken{answer.Token, c.now().Add(time.Duration(answer.ExpiresIn)*time.Second - renewBefore)}, nil
}

func (c *Caller) tokenRequest(ctx context.Context) (*http.Request, error) {
	now := c.now()
	assertion, err := c.key.sign("JWT", false, assertionClaims{
		Issuer: c.clientID, Subject: c.clientID, Audience: c.server.Issuer, ID: rand.Text(), IssuedAt: now.Unix(), ExpiresAt: now.Add(assertionLife).Unix(),
	})
	if err != nil {
		return nil, err
	}
	proof, err := c.proof(http.MethodPost, c.server.TokenEndpoint, "")
	if err != nil {
		return nil, err
	}
	form := url.Values{
		"grant_type": {"client_credentials"}, "client_id": {c.clientID}, "resource": {c.base + resourcePath}, "scope": {scope},
		"client_assertion_type": {assertionType}, "client_assertion": {assertion},
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, c.server.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("DPoP", proof)
	return r, nil
}

func (c *Caller) refusedSignIn(res answer) error {
	var refusal struct {
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if json.Unmarshal(res.body, &refusal) != nil || refusal.Error == "" {
		return fmt.Errorf("signing in failed: %s answered %d", c.server.TokenEndpoint, res.status)
	}
	if refusal.Error == "invalid_client" {
		return fmt.Errorf("AuthZero did not accept the key of the service client %q. Check client_id, and that the public key is registered in the console under Team", c.clientID)
	}
	return fmt.Errorf("signing in failed: %s: %s", refusal.Error, refusal.Description)
}
