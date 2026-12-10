package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"backend/internal/model"
)

const (
	LoginLifetime   = 5 * time.Minute
	SessionLifetime = 24 * time.Hour
	secretSize      = 32
)

var ErrNoAppRole = errors.New("no Silabus role")

type identityProvider interface {
	AuthorizationURL(state, challenge string, register bool) string
	Exchange(ctx context.Context, code, verifier string) (model.Identity, error)
}

type authRepository interface {
	CreateSession(ctx context.Context, user model.User, groupPaths []string, tokenHash [32]byte, expiresAt time.Time) error
	FindSessionUser(ctx context.Context, tokenHash [32]byte) (model.User, error)
	DeleteSession(ctx context.Context, tokenHash [32]byte) error
}

type RoleGroups struct {
	Admin   string
	Teacher string
	Student string
}

type Auth struct {
	provider identityProvider
	sessions authRepository
	groups   RoleGroups
}

func NewAuth(provider identityProvider, sessions authRepository, groups RoleGroups) *Auth {
	return &Auth{provider: provider, sessions: sessions, groups: groups}
}

type Login struct {
	State    string
	Verifier string
	URL      string
}

func (auth *Auth) StartLogin(register bool) (Login, error) {
	state, err := newSecret()
	if err != nil {
		return Login{}, err
	}
	verifier, err := newSecret()
	if err != nil {
		return Login{}, err
	}
	hash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(hash[:])
	return Login{State: state, Verifier: verifier, URL: auth.provider.AuthorizationURL(state, challenge, register)}, nil
}

func (auth *Auth) CompleteLogin(ctx context.Context, code, verifier string) (string, error) {
	identity, err := auth.provider.Exchange(ctx, code, verifier)
	if err != nil {
		return "", err
	}
	role := auth.groups.resolve(identity.Groups)
	if role == "" {
		return "", ErrNoAppRole
	}

	token, err := newSecret()
	if err != nil {
		return "", err
	}

	user := model.User{
		ID: identity.ID, FullName: identity.FullName, FirstName: identity.FirstName,
		LastName: identity.LastName, Email: identity.Email, Role: role,
	}
	if err := auth.sessions.CreateSession(ctx, user, identity.Groups, sha256.Sum256([]byte(token)), time.Now().Add(SessionLifetime)); err != nil {
		return "", err
	}
	return token, nil
}

func (auth *Auth) SessionUser(ctx context.Context, token string) (model.User, error) {
	if !validSecret(token) {
		return model.User{}, model.ErrSessionNotFound
	}
	return auth.sessions.FindSessionUser(ctx, sha256.Sum256([]byte(token)))
}

func (auth *Auth) Logout(ctx context.Context, token string) error {
	if !validSecret(token) {
		return nil
	}
	return auth.sessions.DeleteSession(ctx, sha256.Sum256([]byte(token)))
}

func (groups RoleGroups) resolve(membership []string) model.Role {
	mapping := []struct {
		path string
		role model.Role
	}{
		{groups.Admin, model.RoleAdmin},
		{groups.Teacher, model.RoleTeacher},
		{groups.Student, model.RoleStudent},
	}
	for _, candidate := range mapping {
		for _, group := range membership {
			if candidate.path != "" && (group == candidate.path || strings.HasPrefix(group, candidate.path+"/")) {
				return candidate.role
			}
		}
	}
	return ""
}

func newSecret() (string, error) {
	var secret [secretSize]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", fmt.Errorf("generate login secret: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(secret[:]), nil
}

func validSecret(secret string) bool {
	if len(secret) != base64.RawURLEncoding.EncodedLen(secretSize) {
		return false
	}
	_, err := base64.RawURLEncoding.Strict().DecodeString(secret)
	return err == nil
}
