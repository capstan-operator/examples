// Package services holds the dependencies that the controllers share.
package services

import (
	"context"

	"github.com/capstan-operator/capstan"

	"static-site-operator/resolver"
)

// Services holds the dependencies that the controllers share.
type Services struct {
	// Resolver turns the ref of a StaticSite into a commit.
	Resolver resolver.Resolver
}

// New builds the services with the Git resolver.
func New(env *operator.Env, app *operator.App) Services {
	return Services{Resolver: resolver.Git{}}
}

// From returns the services stored in ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
