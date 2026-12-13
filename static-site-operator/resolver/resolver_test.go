package resolver_test

import (
	"errors"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"

	"static-site-operator/resolver"
)

const (
	branch = "1111111111111111111111111111111111111111"
	tag    = "2222222222222222222222222222222222222222"
	peeled = "3333333333333333333333333333333333333333"
)

func refs() []*plumbing.Reference {
	return []*plumbing.Reference{
		plumbing.NewHashReference("refs/heads/main", plumbing.NewHash(branch)),
		plumbing.NewHashReference("refs/heads/v1", plumbing.NewHash(branch)),
		plumbing.NewHashReference("refs/tags/v1", plumbing.NewHash(tag)),
		plumbing.NewHashReference("refs/tags/v1^{}", plumbing.NewHash(peeled)),
		plumbing.NewHashReference("refs/tags/v2", plumbing.NewHash(tag)),
	}
}

func TestABranchNameGivesTheCommitOfItsHead(t *testing.T) {
	got, err := resolver.Pick(refs(), "main")

	if err != nil {
		t.Fatalf("Pick(refs, %q) error = %v", "main", err)
	}
	if got != branch {
		t.Errorf("Pick(refs, %q) = %q, want %q", "main", got, branch)
	}
}

func TestAFullRefNameGivesItsCommit(t *testing.T) {
	got, err := resolver.Pick(refs(), "refs/tags/v2")

	if err != nil {
		t.Fatalf("Pick(refs, %q) error = %v", "refs/tags/v2", err)
	}
	if got != tag {
		t.Errorf("Pick(refs, %q) = %q, want %q", "refs/tags/v2", got, tag)
	}
}

func TestABranchWinsOverATagOfTheSameName(t *testing.T) {
	got, err := resolver.Pick(refs(), "v1")

	if err != nil {
		t.Fatalf("Pick(refs, %q) error = %v", "v1", err)
	}
	if got != branch {
		t.Errorf("Pick(refs, %q) = %q, want the branch %q", "v1", got, branch)
	}
}

func TestAnAnnotatedTagGivesTheCommitItPointsTo(t *testing.T) {
	refs := []*plumbing.Reference{
		plumbing.NewHashReference("refs/tags/v3", plumbing.NewHash(tag)),
		plumbing.NewHashReference("refs/tags/v3^{}", plumbing.NewHash(peeled)),
	}

	got, err := resolver.Pick(refs, "v3")

	if err != nil {
		t.Fatalf("Pick(refs, %q) error = %v", "v3", err)
	}
	if got != peeled {
		t.Errorf("Pick(refs, %q) = %q, want the peeled commit %q", "v3", got, peeled)
	}
}

func TestAMissingRefIsAnErrNoRef(t *testing.T) {
	_, err := resolver.Pick(refs(), "nope")

	if !errors.Is(err, resolver.ErrNoRef) {
		t.Errorf("Pick(refs, %q) error = %v, want %v", "nope", err, resolver.ErrNoRef)
	}
}

func TestAFullCommitHashIsTakenAsItIsWithoutAskingTheRemote(t *testing.T) {
	got, err := resolver.Git{}.Resolve(t.Context(), "https://invalid.invalid/none.git", branch)

	if err != nil {
		t.Fatalf("Resolve(%q) error = %v", branch, err)
	}
	if got != branch {
		t.Errorf("Resolve(%q) = %q, want %q", branch, got, branch)
	}
}

func TestOnlyAFullHashIsACommit(t *testing.T) {
	tests := []struct {
		name string
		ref  string
		want bool
	}{
		{"full hash", branch, true},
		{"short hash", branch[:12], false},
		{"branch name", "main", false},
		{"hash with an extra digit", branch + "0", false},
		{"empty ref", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolver.IsCommit(tt.ref); got != tt.want {
				t.Errorf("IsCommit(%q) = %v, want %v", tt.ref, got, tt.want)
			}
		})
	}
}
