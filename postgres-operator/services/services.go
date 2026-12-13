// Package services holds the dependencies that the controllers share.
package services

import (
	"context"

	"github.com/capstan-operator/capstan"
)

// Services holds the dependencies that the controllers share.
type Services struct {
	// Registry is the image registry that new Postgres objects pull from.
	Registry string
}

// New reads the services from the environment.
func New(env *operator.Env, app *operator.App) Services {
	return Services{Registry: env.String("POSTGRES_REGISTRY", "")}
}

// From returns the services stored in ctx.
func From(ctx context.Context) *Services {
	return operator.ServicesOf[*Services](ctx)
}
