package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

type Keycloak struct {
	IssuerURL           string
	BackchannelURL      string
	ClientID            string
	ClientSecret        string
	APIOrigin           string
	FrontendURL         string
	AdminGroup          string
	TeacherGroup        string
	StudentGroup        string
	GroupsRootID        string
	LegacyRegistration  bool
	DisableRegistration bool
}

func loadKeycloak() (*Keycloak, error) {
	settings := &Keycloak{
		ClientID:     os.Getenv("KEYCLOAK_CLIENT_ID"),
		ClientSecret: os.Getenv("KEYCLOAK_CLIENT_SECRET"),
		AdminGroup:   os.Getenv("KEYCLOAK_ADMIN_GROUP"),
		TeacherGroup: os.Getenv("KEYCLOAK_TEACHER_GROUP"),
		StudentGroup: os.Getenv("KEYCLOAK_STUDENT_GROUP"),
		GroupsRootID: strings.TrimSpace(os.Getenv("KEYCLOAK_GROUPS_ROOT_ID")),
	}
	issuer := os.Getenv("KEYCLOAK_ISSUER_URL")
	backchannel := os.Getenv("KEYCLOAK_BACKCHANNEL_URL")
	if issuer == "" && backchannel == "" && *settings == (Keycloak{}) {
		return nil, nil
	}

	urls := []struct {
		name      string
		value     string
		allowPath bool
		field     *string
	}{
		{"KEYCLOAK_ISSUER_URL", issuer, true, &settings.IssuerURL},
		{"BASE_URL", os.Getenv("BASE_URL"), false, &settings.APIOrigin},
		{"FRONTEND_URL", os.Getenv("FRONTEND_URL"), false, &settings.FrontendURL},
	}
	for _, setting := range urls {
		value, err := authURL(setting.name, setting.value, setting.allowPath, false)
		if err != nil {
			return nil, err
		}
		*setting.field = value
	}

	settings.BackchannelURL = settings.IssuerURL
	if backchannel != "" {
		value, err := authURL("KEYCLOAK_BACKCHANNEL_URL", backchannel, true, true)
		if err != nil {
			return nil, err
		}
		settings.BackchannelURL = value
	}

	if legacyRegistration := os.Getenv("KEYCLOAK_LEGACY_REGISTRATION"); legacyRegistration != "" {
		enabled, err := strconv.ParseBool(legacyRegistration)
		if err != nil {
			return nil, fmt.Errorf("KEYCLOAK_LEGACY_REGISTRATION must be a boolean")
		}
		settings.LegacyRegistration = enabled
	}

	switch os.Getenv("AUTH_REGISTRATION_ENABLED") {
	case "", "true":
	case "false":
		settings.DisableRegistration = true
	default:
		return nil, fmt.Errorf("AUTH_REGISTRATION_ENABLED must be true or false")
	}

	if strings.TrimSpace(settings.ClientID) == "" || strings.TrimSpace(settings.ClientSecret) == "" {
		return nil, fmt.Errorf("KEYCLOAK_CLIENT_ID and KEYCLOAK_CLIENT_SECRET are required")
	}
	for name, group := range map[string]string{
		"KEYCLOAK_ADMIN_GROUP":   settings.AdminGroup,
		"KEYCLOAK_TEACHER_GROUP": settings.TeacherGroup,
		"KEYCLOAK_STUDENT_GROUP": settings.StudentGroup,
	} {
		if !strings.HasPrefix(group, "/") || strings.HasSuffix(group, "/") {
			return nil, fmt.Errorf("%s must be a full Keycloak group path", name)
		}
	}
	if settings.AdminGroup == settings.TeacherGroup || settings.AdminGroup == settings.StudentGroup ||
		settings.TeacherGroup == settings.StudentGroup {
		return nil, fmt.Errorf("Keycloak role groups must be distinct")
	}
	if settings.GroupsRootID != "" {
		var rootID pgtype.UUID
		if err := rootID.Scan(settings.GroupsRootID); err != nil || !rootID.Valid {
			return nil, fmt.Errorf("KEYCLOAK_GROUPS_ROOT_ID must be a UUID")
		}
		settings.GroupsRootID = rootID.String()
	}
	return settings, nil
}

func authURL(name, value string, allowPath, allowInternalHTTP bool) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil ||
		parsed.ForceQuery || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("%s must be an absolute URL without credentials, query, or fragment", name)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", fmt.Errorf("%s must use HTTP or HTTPS", name)
	}
	host := parsed.Hostname()
	allowHTTP := allowInternalHTTP || host == "localhost" || net.ParseIP(host).IsLoopback()
	if parsed.Scheme == "http" && !allowHTTP {
		return "", fmt.Errorf("%s must use HTTPS or localhost HTTP", name)
	}
	if !allowPath && parsed.EscapedPath() != "" && parsed.EscapedPath() != "/" {
		return "", fmt.Errorf("%s must be an origin without a path", name)
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}
