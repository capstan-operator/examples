// Package tests boots the operator against a test cluster.
package tests

import (
	"context"
	"sync"
	"testing"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	"static-site-operator/bootstrap"
	"static-site-operator/resolver"
	"static-site-operator/services"
)

// Commit is the commit that the ref main resolves to in tests.
const Commit = "0123456789abcdef0123456789abcdef01234567"

// Refs is a resolver whose refs a test can move while the operator runs.
type Refs struct {
	mu      sync.Mutex
	commits map[string]string
}

// NewRefs returns Refs where main is Commit.
func NewRefs() *Refs { return &Refs{commits: map[string]string{"main": Commit}} }

// Set points ref at commit.
func (r *Refs) Set(ref, commit string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.commits[ref] = commit
}

// Resolve returns the commit of ref.
func (r *Refs) Resolve(ctx context.Context, repository, ref string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return resolver.Fake{Commits: r.commits}.Resolve(ctx, repository, ref)
}

// New boots the operator from bootstrap.Options() against a test cluster, where the ref main is Commit.
func New(t testing.TB, with ...operatortest.Option) *operatortest.Cluster {
	return NewResolving(t, NewRefs(), with...)
}

// NewResolving is New with another resolver.
func NewResolving(t testing.TB, r resolver.Resolver, with ...operatortest.Option) *operatortest.Cluster {
	opts := bootstrap.Options()
	opts.Services = operator.BuildServices(func(*operator.Env, *operator.App) services.Services {
		return services.Services{Resolver: r}
	})

	return operatortest.New(t, opts, with...)
}
