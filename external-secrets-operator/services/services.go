// Package services holds what the controllers share, such as the Vault client factory.
package services

import (
	"context"
	"strings"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclient"

	v1 "external-secrets-operator/api/v1"
	"external-secrets-operator/vault"
)

// Services is what the controllers share.
type Services struct {
	HTTP         *httpclient.Client
	FakeAPIAddr  string
	FakeAPIToken string
}

// New builds Services that call out with the HTTP client of the application.
func New(env *operator.Env, app *operator.App) Services {
	return Services{
		HTTP:         app.HTTP(),
		FakeAPIAddr:  strings.TrimSpace(env.String("FAKE_API_ADDR", ":8090")),
		FakeAPIToken: strings.TrimSpace(env.String("FAKE_API_TOKEN", "")),
	}
}

// VaultFor returns a client for the key-value API of store, authenticated with the token in token.
func (s *Services) VaultFor(store *v1.SecretStore, token *corev1.Secret) *vault.Client {
	return vault.New(s.HTTP, store.Spec.Server, string(token.Data[v1.TokenKey]))
}

// From returns the Services of the operator that handles ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
