package keycloak

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestListGroups_ReadsAllPagesAndMapsCOSAttributes(t *testing.T) {
	const (
		issuer = "https://identity.example.test/auth/realms/college"
		rootID = "e2ad6b24-f4b5-4ed1-9de2-c4225ea62966"
	)
	client := NewClient(issuer, issuer, "silabus", "secret", "", false)
	client.httpClient.Transport = testTransport(func(request *http.Request) (*http.Response, error) {
		var body string
		switch request.URL.Path {
		case "/auth/realms/college/protocol/openid-connect/token":
			if err := request.ParseForm(); err != nil || request.Form.Get("grant_type") != "client_credentials" {
				return nil, fmt.Errorf("unexpected token request")
			}
			body = `{"access_token":"service-token"}`
		case "/auth/admin/realms/college/groups/" + rootID + "/children":
			if request.Header.Get("Authorization") != "Bearer service-token" ||
				request.URL.Query().Get("briefRepresentation") != "false" {
				return nil, fmt.Errorf("unexpected group request")
			}
			switch request.URL.Query().Get("first") {
			case "0":
				body = `[{"id":"e450a2b2-c7c2-46eb-863e-931b5e7b696e","name":"IT-101","path":"/Students/IT-101","attributes":{"mail":["Technician"],"description":["IT"]}}]`
			case "1":
				body = `[{"id":"0362c12f-54ff-4fcf-a643-d470e65fd434","name":"IT-102","path":"/Students/IT-102"}]`
			case "2":
				body = "[]"
			default:
				return nil, fmt.Errorf("unexpected page offset")
			}
		default:
			return nil, fmt.Errorf("unexpected path %s", request.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	groups, err := client.ListGroups(context.Background(), rootID)
	if err != nil || len(groups) != 2 {
		t.Fatalf("ListGroups returned %d groups, error %v", len(groups), err)
	}
	first := groups[0]
	if first.Path != "/Students/IT-101" || first.Qualification == nil || *first.Qualification != "Technician" ||
		first.Specialty == nil || *first.Specialty != "IT" || groups[1].Name != "IT-102" {
		t.Fatalf("unexpected group mapping: %+v", groups)
	}
}
