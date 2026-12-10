package keycloak

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"backend/internal/model"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	oidcPath        = "/protocol/openid-connect"
	requestTimeout  = 5 * time.Second
	maxResponseSize = 1 << 20
)

type Client struct {
	issuerURL          string
	backchannelURL     string
	clientID           string
	clientSecret       string
	callbackURL        string
	legacyRegistration bool
	httpClient         http.Client
}

func NewClient(issuerURL, backchannelURL, clientID, clientSecret, callbackURL string, legacyRegistration bool) *Client {
	return &Client{
		issuerURL:          issuerURL,
		backchannelURL:     backchannelURL,
		clientID:           clientID,
		clientSecret:       clientSecret,
		callbackURL:        callbackURL,
		legacyRegistration: legacyRegistration,
		httpClient: http.Client{
			Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (client *Client) AuthorizationURL(state, challenge string, register bool) string {
	query := url.Values{
		"client_id":             {client.clientID},
		"redirect_uri":          {client.callbackURL},
		"response_type":         {"code"},
		"scope":                 {"openid profile email"},
		"state":                 {state},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}
	path := "/auth"
	switch {
	case register && client.legacyRegistration:
		path = "/registrations"
	case register:
		query.Set("prompt", "create")
	}
	return client.issuerURL + oidcPath + path + "?" + query.Encode()
}

func (client *Client) LogoutURL(frontendURL string) string {
	query := url.Values{
		"client_id":                {client.clientID},
		"post_logout_redirect_uri": {frontendURL + "/"},
	}
	return client.issuerURL + oidcPath + "/logout?" + query.Encode()
}

func (client *Client) Exchange(ctx context.Context, code, verifier string) (model.Identity, error) {
	form := url.Values{
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {client.callbackURL},
		"code":          {code},
		"code_verifier": {verifier},
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	status, err := client.postForm(ctx, "/token", form, &tokens)
	if err != nil {
		return model.Identity{}, fmt.Errorf("exchange authorization code: %w", err)
	}
	if status == http.StatusBadRequest {
		return model.Identity{}, fmt.Errorf("Keycloak rejected the authorization code: %w", model.ErrInvalidIdentity)
	}
	if status != http.StatusOK {
		return model.Identity{}, fmt.Errorf("exchange authorization code: Keycloak returned HTTP %d", status)
	}
	if tokens.AccessToken == "" {
		return model.Identity{}, fmt.Errorf("Keycloak did not return an access token: %w", model.ErrInvalidIdentity)
	}
	return client.introspect(ctx, tokens.AccessToken)
}

type introspection struct {
	Active    bool     `json:"active"`
	Issuer    string   `json:"iss"`
	ClientID  string   `json:"client_id"`
	Subject   string   `json:"sub"`
	FullName  *string  `json:"name"`
	FirstName *string  `json:"given_name"`
	LastName  *string  `json:"family_name"`
	Email     *string  `json:"email"`
	Groups    []string `json:"groups"`
}

func (client *Client) introspect(ctx context.Context, token string) (model.Identity, error) {
	form := url.Values{"token": {token}, "token_type_hint": {"access_token"}}
	var claims introspection
	status, err := client.postForm(ctx, "/token/introspect", form, &claims)
	if err != nil {
		return model.Identity{}, fmt.Errorf("verify Keycloak access token: %w", err)
	}
	if status != http.StatusOK {
		return model.Identity{}, fmt.Errorf("verify Keycloak access token: Keycloak returned HTTP %d", status)
	}
	switch {
	case !claims.Active:
		return model.Identity{}, fmt.Errorf("Keycloak access token is inactive: %w", model.ErrInvalidIdentity)
	case claims.Issuer != client.issuerURL:
		return model.Identity{}, fmt.Errorf("Keycloak token issuer does not match the configured issuer: %w", model.ErrInvalidIdentity)
	case claims.ClientID != client.clientID:
		return model.Identity{}, fmt.Errorf("Keycloak token client ID does not match the configured client: %w", model.ErrInvalidIdentity)
	}

	var id pgtype.UUID
	if err := id.Scan(claims.Subject); err != nil || !id.Valid {
		return model.Identity{}, fmt.Errorf("Keycloak token target user ID is not a UUID: %w", model.ErrInvalidIdentity)
	}
	return model.Identity{
		ID: id.String(), FullName: claims.FullName, FirstName: claims.FirstName,
		LastName: claims.LastName, Email: claims.Email, Groups: claims.Groups,
	}, nil
}

func (client *Client) postForm(ctx context.Context, path string, form url.Values, result any) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.backchannelURL+oidcPath+path, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, errors.New("create Keycloak request")
	}
	request.SetBasicAuth(url.QueryEscape(client.clientID), url.QueryEscape(client.clientSecret))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response, err := client.httpClient.Do(request)
	if err != nil {
		return 0, errors.New("send Keycloak request")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return response.StatusCode, nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(result); err != nil {
		return response.StatusCode, errors.New("decode Keycloak response")
	}
	return response.StatusCode, nil
}
