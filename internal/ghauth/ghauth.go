// Package ghauth is a minimal GitHub OAuth (web application flow) client. It
// asks for no scopes, so GitHub only shares the public profile, and it keeps
// nothing: the access token is used for one /user call and then dropped, and
// only the numeric id and login of the account are returned.
package ghauth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const (
	defaultAuthorizeURL = "https://github.com/login/oauth/authorize"
	defaultTokenURL     = "https://github.com/login/oauth/access_token"
	defaultAPIURL       = "https://api.github.com"
	maxBody             = 64 << 10
	userAgent           = "agents-of-nullhaven"
)

var loginRE = regexp.MustCompile(`^[A-Za-z0-9-]{1,39}$`)

// Client talks to GitHub. Empty URL fields use GitHub's real endpoints; tests
// point them at a fake.
type Client struct {
	ClientID, ClientSecret         string
	AuthorizeURL, TokenURL, APIURL string
	HTTP                           *http.Client
}

// User is the part of a GitHub profile the game keeps.
type User struct {
	ID    int64
	Login string
}

// Configured reports whether both the client id and secret are set.
func (c *Client) Configured() bool { return c.ClientID != "" && c.ClientSecret != "" }

func or(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

var defaultHTTP = &http.Client{Timeout: 10 * time.Second, CheckRedirect: noRedirect}

// httpc never follows redirects: GitHub's endpoints do not redirect, and a
// 307/308 would replay the form body (with the client secret) to wherever it
// points. A redirect comes back as a non-2xx status and fails the call.
func (c *Client) httpc() *http.Client {
	if c.HTTP != nil {
		cp := *c.HTTP
		cp.CheckRedirect = noRedirect
		return &cp
	}
	return defaultHTTP
}

func noRedirect(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

// AuthURL is where to send the browser to sign in. No scope is requested.
func (c *Client) AuthURL(state, redirectURI string) string {
	q := url.Values{}
	q.Set("client_id", c.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("state", state)
	q.Set("allow_signup", "true")
	base := or(c.AuthorizeURL, defaultAuthorizeURL)
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	return base + sep + q.Encode()
}

// User exchanges the code for a token, reads the signed-in account and
// discards the token.
func (c *Client) User(ctx context.Context, code, redirectURI string) (User, error) {
	token, err := c.exchange(ctx, code, redirectURI)
	if err != nil {
		return User{}, err
	}
	return c.fetchUser(ctx, token)
}

func readBody(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxBody {
		return nil, errors.New("response too large")
	}
	return b, nil
}

func (c *Client) exchange(ctx context.Context, code, redirectURI string) (string, error) {
	form := url.Values{
		"client_id":     {c.ClientID},
		"client_secret": {c.ClientSecret},
		"code":          {code},
		"redirect_uri":  {redirectURI},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, or(c.TokenURL, defaultTokenURL), strings.NewReader(form.Encode()))
	if err != nil {
		return "", errors.New("github token request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.httpc().Do(req)
	if err != nil {
		return "", fmt.Errorf("github token request: %w", scrub(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("github token request: status %d", resp.StatusCode)
	}
	b, err := readBody(resp.Body)
	if err != nil {
		return "", fmt.Errorf("github token response: %w", err)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", errors.New("github token response: bad JSON")
	}
	if out.Error != "" {
		return "", fmt.Errorf("github refused the code: %s", out.Error)
	}
	if out.AccessToken == "" {
		return "", errors.New("github token response: no access token")
	}
	return out.AccessToken, nil
}

func (c *Client) fetchUser(ctx context.Context, token string) (User, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(or(c.APIURL, defaultAPIURL), "/")+"/user", nil)
	if err != nil {
		return User{}, errors.New("github user request failed")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", userAgent)
	resp, err := c.httpc().Do(req)
	if err != nil {
		return User{}, fmt.Errorf("github user request: %w", scrub(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return User{}, fmt.Errorf("github user request: status %d", resp.StatusCode)
	}
	b, err := readBody(resp.Body)
	if err != nil {
		return User{}, fmt.Errorf("github user response: %w", err)
	}
	var u struct {
		ID    int64  `json:"id"`
		Login string `json:"login"`
	}
	if err := json.Unmarshal(b, &u); err != nil {
		return User{}, errors.New("github user response: bad JSON")
	}
	if u.ID <= 0 || !loginRE.MatchString(u.Login) {
		return User{}, errors.New("github user response: invalid id or login")
	}
	return User{ID: u.ID, Login: u.Login}, nil
}

// scrub drops the request URL from transport errors (it carries no secret, but
// keeps messages short) and keeps the cause, so context errors stay matchable.
func scrub(err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err
	}
	return err
}
