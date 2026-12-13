// Package tests boots the operator against a test cluster.
package tests

import (
	"testing"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	"network-block-operator/bootstrap"
	"network-block-operator/catalog"
	"network-block-operator/services"
)

// New boots the operator from bootstrap.Options() against a test cluster, with a catalog that knows no provider.
func New(t testing.TB, with ...operatortest.Option) *operatortest.Cluster {
	t.Helper()

	return NewCataloged(t, catalog.Fake{}, with...)
}

// NewCataloged is New with another catalog.
func NewCataloged(t testing.TB, cat catalog.Catalog, with ...operatortest.Option) *operatortest.Cluster {
	t.Helper()

	opts := bootstrap.Options()
	opts.Services = operator.BuildServices(func(*operator.Env, *operator.App) services.Services {
		return services.Services{Catalog: cat}
	})

	return operatortest.New(t, opts, with...)
}
