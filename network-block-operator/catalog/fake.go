package catalog

import (
	"context"
	"fmt"
)

// Fake answers from a table of providers. A provider that is not in the table is unavailable. Tests use it.
type Fake map[string][]Range

// Ranges returns the ranges set for provider.
func (f Fake) Ranges(_ context.Context, provider string) ([]Range, error) {
	ranges, ok := f[provider]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnavailable, provider)
	}

	return ranges, nil
}
