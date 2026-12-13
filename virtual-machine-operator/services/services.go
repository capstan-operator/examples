// Package services holds what the controllers share, such as the provider client factory.
package services

import (
	"context"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclient"

	"virtual-machine-operator/provider"
)

// Services is what the controllers share.
type Services struct {
	HTTP *httpclient.Client
}

// New builds Services that call out with the HTTP client of the application.
func New(env *operator.Env, app *operator.App) Services {
	return Services{HTTP: app.HTTP()}
}

// Provider returns a client for the provider API at endpoint, authenticated with token.
func (s *Services) Provider(endpoint, token string) *provider.Client {
	return provider.New(s.HTTP, endpoint, token)
}

// From returns the Services of the operator that handles ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
