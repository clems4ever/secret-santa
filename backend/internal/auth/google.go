package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"secretsanta/internal/santa"
)

// Google endpoints.
const (
	GoogleAuthURL     = "https://accounts.google.com/o/oauth2/v2/auth"
	GoogleTokenURL    = "https://oauth2.googleapis.com/token" //nolint:gosec // G101: a public endpoint URL, not a credential
	GoogleUserInfoURL = "https://openidconnect.googleapis.com/v1/userinfo"
)

// Google signs users in with Google OAuth 2.0 / OpenID Connect.
type Google struct {
	ClientID, ClientSecret            string
	AuthEndpoint, TokenEndpoint, User string
	HTTP                              *http.Client
}

// NewGoogle returns a provider talking to the real Google endpoints.
func NewGoogle(clientID, clientSecret string, client *http.Client) *Google {
	return &Google{
		ClientID: clientID, ClientSecret: clientSecret,
		AuthEndpoint: GoogleAuthURL, TokenEndpoint: GoogleTokenURL, User: GoogleUserInfoURL,
		HTTP: client,
	}
}

// AuthURL implements Provider.
func (g *Google) AuthURL(state, redirectURI string) string {
	v := url.Values{
		"client_id":     {g.ClientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {"openid email profile"},
		"state":         {state},
		"prompt":        {"select_account"},
	}
	return g.AuthEndpoint + "?" + v.Encode()
}

// Exchange implements Provider.
func (g *Google) Exchange(ctx context.Context, code, redirectURI string) (santa.User, error) {
	if code == "" {
		return santa.User{}, errors.New("missing code")
	}
	form := url.Values{
		"code":          {code},
		"client_id":     {g.ClientID},
		"client_secret": {g.ClientSecret},
		"redirect_uri":  {redirectURI},
		"grant_type":    {"authorization_code"},
	}
	// G704: endpoints are Google's fixed URLs (overridden only in tests), never user input.
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, g.TokenEndpoint, strings.NewReader(form.Encode())) //nolint:gosec // G704: fixed endpoint
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := g.do(req, &tok); err != nil {
		return santa.User{}, fmt.Errorf("token exchange: %w", err)
	}
	if tok.AccessToken == "" {
		return santa.User{}, errors.New("token exchange: no access token")
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, g.User, http.NoBody) //nolint:gosec // G704: fixed endpoint
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	var info struct {
		Sub      string `json:"sub"`
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
		Name     string `json:"name"`
		Picture  string `json:"picture"`
	}
	if err := g.do(req, &info); err != nil {
		return santa.User{}, fmt.Errorf("userinfo: %w", err)
	}
	if info.Sub == "" || !info.Verified {
		return santa.User{}, errors.New("userinfo: unverified account")
	}
	name := info.Name
	if name == "" {
		name = info.Email
	}
	return santa.User{ID: "google:" + info.Sub, Email: info.Email, Name: name, Picture: info.Picture}, nil
}

func (g *Google) do(req *http.Request, out any) error {
	res, err := g.HTTP.Do(req) //nolint:gosec // G704: requests are built above for fixed endpoints
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
