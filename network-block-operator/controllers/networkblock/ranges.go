package networkblock

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"go4.org/netipx"

	v1 "network-block-operator/api/v1"
	"network-block-operator/catalog"
)

func ranges(ctx context.Context, cat catalog.Catalog, entries []v1.Entry) ([]netip.Prefix, error) {
	var set netipx.IPSetBuilder
	for _, entry := range entries {
		prefixes, err := entryPrefixes(ctx, cat, entry)
		if err != nil {
			return nil, err
		}
		for _, p := range prefixes {
			set.AddPrefix(p)
		}
	}

	merged, err := set.IPSet()
	if err != nil {
		return nil, err
	}

	return merged.Prefixes(), nil
}

func entryPrefixes(ctx context.Context, cat catalog.Catalog, entry v1.Entry) ([]netip.Prefix, error) {
	if entry.Provider == "" {
		prefix, err := netip.ParsePrefix(entry.CIDR)
		if err != nil || !prefix.Addr().Is4() {
			return nil, fmt.Errorf("%q is not an IPv4 CIDR", entry.CIDR)
		}

		return []netip.Prefix{prefix.Masked()}, nil
	}

	published, err := cat.Ranges(ctx, entry.Provider)
	if err != nil {
		return nil, err
	}

	var out []netip.Prefix
	for _, r := range published {
		if r.Prefix.Addr().Is4() && matches(entry.Regions, r.Region) && matches(entry.Services, r.Service) {
			out = append(out, r.Prefix)
		}
	}

	return out, nil
}

func matches(wanted []string, value string) bool {
	return len(wanted) == 0 || slices.ContainsFunc(wanted, func(w string) bool { return strings.EqualFold(w, value) })
}
