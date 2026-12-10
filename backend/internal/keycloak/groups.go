package keycloak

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

	"backend/internal/model"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	groupPageSize          = 100
	qualificationAttribute = "mail"
	specialtyAttribute     = "description"
)

type groupRepresentation struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	Path       string              `json:"path"`
	Attributes map[string][]string `json:"attributes"`
}

func (client *Client) ListGroups(ctx context.Context, rootID string) ([]model.KeycloakGroup, error) {
	base, realm, found := strings.Cut(client.backchannelURL, "/realms/")
	if !found || realm == "" || strings.Contains(realm, "/") {
		return nil, errors.New("invalid Keycloak realm URL")
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	status, err := client.postForm(ctx, "/token", url.Values{"grant_type": {"client_credentials"}}, &token)
	if err != nil {
		return nil, fmt.Errorf("request service account token: %w", err)
	}
	if status != http.StatusOK || token.AccessToken == "" {
		return nil, fmt.Errorf("Keycloak service account token unavailable (HTTP %d)", status)
	}

	endpoint := base + "/admin/realms/" + realm + "/groups/" + url.PathEscape(rootID) + "/children"
	groups := make([]model.KeycloakGroup, 0)
	seen := make(map[string]bool)
	for offset := 0; ; {
		page, err := client.groupPage(ctx, endpoint, token.AccessToken, offset)
		if err != nil {
			return nil, err
		}
		if len(page) == 0 {
			return groups, nil
		}
		for _, entry := range page {
			var id pgtype.UUID
			if err := id.Scan(entry.ID); err != nil || !id.Valid || strings.TrimSpace(entry.Name) == "" ||
				!strings.HasPrefix(entry.Path, "/") || seen[id.String()] {
				return nil, errors.New("invalid or repeated Keycloak group")
			}
			seen[id.String()] = true
			groups = append(groups, model.KeycloakGroup{
				Group: model.Group{
					ID:            id.String(),
					Name:          entry.Name,
					Qualification: firstAttribute(entry, qualificationAttribute),
					Specialty:     firstAttribute(entry, specialtyAttribute),
				},
				Path: entry.Path,
			})
		}
		offset += len(page)
	}
}

func (client *Client) groupPage(ctx context.Context, endpoint, token string, offset int) ([]groupRepresentation, error) {
	query := url.Values{
		"first": {strconv.Itoa(offset)}, "max": {strconv.Itoa(groupPageSize)}, "briefRepresentation": {"false"},
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, errors.New("create Keycloak groups request")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := client.httpClient.Do(request)
	if err != nil {
		return nil, errors.New("send Keycloak groups request")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Keycloak groups returned HTTP %d", response.StatusCode)
	}
	var groups []groupRepresentation
	if err := json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(&groups); err != nil || groups == nil {
		return nil, errors.New("decode Keycloak groups response")
	}
	return groups, nil
}

func firstAttribute(group groupRepresentation, name string) *string {
	values := group.Attributes[name]
	if len(values) == 0 {
		return nil
	}
	return &values[0]
}
