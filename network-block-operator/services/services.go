// Package services holds what the controllers share, such as the provider catalog.
package services

import (
	"context"

	"github.com/capstan-operator/capstan"

	"network-block-operator/catalog"
)

// Services is what the controllers share.
type Services struct {
	Catalog catalog.Catalog
}

// New builds Services with a catalog that fetches from the providers.
func New(env *operator.Env, app *operator.App) Services {
	return Services{Catalog: catalog.NewProviders(nil)}
}

// From returns the Services of the operator that handles ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
