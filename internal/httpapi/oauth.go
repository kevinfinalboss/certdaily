package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/oauth2"

	"github.com/doublekt-corporate/certdaily/internal/store"
)

var errNoVerifiedEmail = errors.New("the provider has no verified email for this account")

// OAuthProvider is a sign-in provider that uses the OAuth 2.0 code flow with PKCE.
type OAuthProvider struct {
	Name         string
	ClientID     string
	ClientSecret string
	Endpoint     oauth2.Endpoint
	Scopes       []string
	// Profile reads the signed-in person with a client that carries their token.
	Profile func(ctx context.Context, c *http.Client) (store.Profile, error)
}

func (p *OAuthProvider) config(public *url.URL) *oauth2.Config {
	redirect := *public
	redirect.Path = "/api/v1/auth/" + p.Name + "/callback"
	redirect.RawQuery = ""
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: p.ClientSecret,
		Endpoint:     p.Endpoint,
		Scopes:       p.Scopes,
		RedirectURL:  redirect.String(),
	}
}

func getJSON(ctx context.Context, c *http.Client, rawURL string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close() //nolint:errcheck
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", rawURL, res.Status)
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(v)
}

// httpsOnly drops avatar URLs that are not HTTPS.
func httpsOnly(raw string) string {
	if u, err := url.Parse(raw); err == nil && u.Scheme == "https" && u.Host != "" {
		return raw
	}
	return ""
}

// GitHub signs in with a GitHub account and its primary verified email.
func GitHub(clientID, clientSecret string) *OAuthProvider {
	return &OAuthProvider{
		Name:         "github",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://github.com/login/oauth/authorize",
			TokenURL: "https://github.com/login/oauth/access_token",
		},
		Scopes: []string{"read:user", "user:email"},
		Profile: func(ctx context.Context, c *http.Client) (store.Profile, error) {
			var u struct {
				ID        int64  `json:"id"`
				Login     string `json:"login"`
				Name      string `json:"name"`
				AvatarURL string `json:"avatar_url"`
			}
			if err := getJSON(ctx, c, "https://api.github.com/user", &u); err != nil {
				return store.Profile{}, err
			}
			var emails []struct {
				Email    string `json:"email"`
				Primary  bool   `json:"primary"`
				Verified bool   `json:"verified"`
			}
			if err := getJSON(ctx, c, "https://api.github.com/user/emails", &emails); err != nil {
				return store.Profile{}, err
			}
			email := ""
			for _, e := range emails {
				if e.Verified && (e.Primary || email == "") {
					email = e.Email
				}
			}
			if email == "" || u.ID == 0 {
				return store.Profile{}, errNoVerifiedEmail
			}
			name := strings.TrimSpace(u.Name)
			if name == "" {
				name = u.Login
			}
			return store.Profile{
				Provider: "github", Subject: strconv.FormatInt(u.ID, 10),
				Email: email, Name: name, AvatarURL: httpsOnly(u.AvatarURL),
			}, nil
		},
	}
}

// Google signs in with a Google account whose email Google has verified.
func Google(clientID, clientSecret string) *OAuthProvider {
	return &OAuthProvider{
		Name:         "google",
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://accounts.google.com/o/oauth2/v2/auth",
			TokenURL: "https://oauth2.googleapis.com/token",
		},
		Scopes: []string{"openid", "email", "profile"},
		Profile: func(ctx context.Context, c *http.Client) (store.Profile, error) {
			var u struct {
				Sub           string `json:"sub"`
				Email         string `json:"email"`
				EmailVerified bool   `json:"email_verified"`
				Name          string `json:"name"`
				Picture       string `json:"picture"`
			}
			if err := getJSON(ctx, c, "https://openidconnect.googleapis.com/v1/userinfo", &u); err != nil {
				return store.Profile{}, err
			}
			if u.Sub == "" || u.Email == "" || !u.EmailVerified {
				return store.Profile{}, errNoVerifiedEmail
			}
			return store.Profile{
				Provider: "google", Subject: u.Sub,
				Email: u.Email, Name: strings.TrimSpace(u.Name), AvatarURL: httpsOnly(u.Picture),
			}, nil
		},
	}
}
