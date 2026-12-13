// Package resolver turns the ref of a Git repository into a commit.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/storage/memory"
)

const timeout = 30 * time.Second

// ErrNoRef means the repository has no branch, tag or ref of that name.
var ErrNoRef = errors.New("no such ref")

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Resolver turns a ref of a repository into the commit it points to.
type Resolver interface {
	Resolve(ctx context.Context, repository, ref string) (string, error)
}

// IsCommit tells whether ref is a full commit hash, which never moves.
func IsCommit(ref string) bool { return fullCommit.MatchString(ref) }

// Git asks the remote for its refs. It needs no git binary.
type Git struct{}

// Resolve returns the commit of a branch, a tag or a full ref name. A full commit hash is returned as it is.
func (Git) Resolve(ctx context.Context, repository, ref string) (string, error) {
	if IsCommit(ref) {
		return ref, nil
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	remote := git.NewRemote(memory.NewStorage(), &gitconfig.RemoteConfig{Name: "origin", URLs: []string{repository}})
	refs, err := remote.ListContext(ctx, &git.ListOptions{PeelingOption: git.AppendPeeled})
	if err != nil {
		return "", fmt.Errorf("list %q: %w", repository, err)
	}

	return Pick(refs, ref)
}

// Pick finds the commit of ref among the refs of a remote. A branch wins over a tag, and a tag gives the commit it points to.
func Pick(refs []*plumbing.Reference, ref string) (string, error) {
	found := map[string]string{}
	for _, r := range refs {
		found[r.Name().String()] = r.Hash().String()
	}

	for _, name := range []string{ref, "refs/heads/" + ref, "refs/tags/" + ref + "^{}", "refs/tags/" + ref} {
		if hash, ok := found[name]; ok {
			return hash, nil
		}
	}

	return "", fmt.Errorf("ref %q: %w", ref, ErrNoRef)
}
