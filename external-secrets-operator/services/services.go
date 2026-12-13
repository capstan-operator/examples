// Package services holds what the controllers share, such as the Vault client factory.
package services

import (
	"context"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclient"

	"external-secrets-operator/vault"
)

// Services is what the controllers share.
type Services struct {
	HTTP *httpclient.Client
}

// New builds Services that call out with the HTTP client of the application.
func New(env *operator.Env, app *operator.App) Services {
	return Services{HTTP: app.HTTP()}
}

// Vault returns a client for the key-value API at server, authenticated with token.
func (s *Services) Vault(server, token string) *vault.Client {
	return vault.New(s.HTTP, server, token)
}

// From returns the Services of the operator that handles ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
