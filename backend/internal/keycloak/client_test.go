package keycloak

import (
	"net/url"
	"testing"
)

func TestAuthorizationURL_Registration(t *testing.T) {
	tests := []struct {
		name   string
		legacy bool
		path   string
		prompt string
	}{
		{"standard", false, "/auth", "create"},
		{"legacy", true, "/registrations", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			issuer := "https://identity.example.test/realms/silabus"
			client := NewClient(issuer, issuer, "silabus", "test-secret", "https://api.example.test/callback", test.legacy)
			address, err := url.Parse(client.AuthorizationURL("state", "challenge", true))
			if err != nil {
				t.Fatal(err)
			}
			query := address.Query()
			if address.Path != "/realms/silabus"+oidcPath+test.path || query.Get("prompt") != test.prompt {
				t.Errorf("unexpected registration endpoint %s", address)
			}
			if query.Get("state") != "state" || query.Get("code_challenge_method") != "S256" || query.Get("code_challenge") != "challenge" {
				t.Error("registration URL is missing state or PKCE")
			}
		})
	}
}
