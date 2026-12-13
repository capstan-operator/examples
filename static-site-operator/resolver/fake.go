package resolver

import (
	"context"
	"fmt"
)

// Fake answers from a table of refs, and fails for the others. Tests use it.
type Fake struct {
	Commits map[string]string
	Err     error
}

// Resolve returns the commit set for ref, or the error of the fake.
func (f Fake) Resolve(_ context.Context, _, ref string) (string, error) {
	if f.Err != nil {
		return "", f.Err
	}
	if commit, ok := f.Commits[ref]; ok {
		return commit, nil
	}

	return "", fmt.Errorf("ref %q: %w", ref, ErrNoRef)
}
