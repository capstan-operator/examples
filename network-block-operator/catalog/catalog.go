// Package catalog lists the IPv4 ranges that cloud providers publish.
package catalog

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/capstan-operator/capstan/date"
	"github.com/capstan-operator/capstan/httpclient"
)

// ErrUnavailable means a provider was never fetched and cannot be fetched now.
var ErrUnavailable = errors.New("provider unavailable")

// Range is an IPv4 range that a provider publishes, with the region and the service it belongs to.
type Range struct {
	Prefix  netip.Prefix
	Region  string
	Service string
}

// Catalog lists the IPv4 ranges of a cloud provider.
type Catalog interface {
	Ranges(ctx context.Context, provider string) ([]Range, error)
}

type source struct {
	url   string
	parse func(*httpclient.Response) ([]Range, error)
}

// Providers fetches the ranges over HTTP. It keeps what it fetched, and serves the last known ranges when a fetch fails.
type Providers struct {
	HTTP   *httpclient.Client
	MaxAge time.Duration

	sources map[string]source
	mu      sync.Mutex
	known   map[string]fetched
}

type fetched struct {
	ranges []Range
	at     time.Time
}

// NewProviders returns Providers that fetch a provider again once its ranges are older than an hour.
func NewProviders(client *httpclient.Client) *Providers {
	return &Providers{
		HTTP:   client,
		MaxAge: time.Hour,
		sources: map[string]source{
			"aws":        {"https://ip-ranges.amazonaws.com/ip-ranges.json", parseAWS},
			"google":     {"https://www.gstatic.com/ipranges/cloud.json", parseGoogle},
			"cloudflare": {"https://www.cloudflare.com/ips-v4", parseCloudflare},
		},
	}
}

// Ranges returns the ranges of provider.
func (p *Providers) Ranges(ctx context.Context, provider string) ([]Range, error) {
	src, ok := p.sources[provider]
	if !ok {
		return nil, fmt.Errorf("%w: unknown provider %q", ErrUnavailable, provider)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	now := date.Now(ctx)
	last, seen := p.known[provider]
	if seen && now.Sub(last.at) < p.MaxAge {
		return last.ranges, nil
	}

	ranges, err := p.fetch(ctx, src)
	switch {
	case err == nil:
		if p.known == nil {
			p.known = map[string]fetched{}
		}
		p.known[provider] = fetched{ranges: ranges, at: now}

		return ranges, nil
	case seen:
		return last.ranges, nil
	}

	return nil, fmt.Errorf("%w: %s: %w", ErrUnavailable, provider, err)
}

func (p *Providers) fetch(ctx context.Context, src source) ([]Range, error) {
	res, err := p.HTTP.EnsureSuccessful().Get(ctx, src.url)
	if err != nil {
		return nil, err
	}

	return src.parse(res)
}

type awsDocument struct {
	Prefixes []struct {
		Prefix  string `json:"ip_prefix"`
		Region  string `json:"region"`
		Service string `json:"service"`
	} `json:"prefixes"`
}

func parseAWS(res *httpclient.Response) ([]Range, error) {
	doc, err := res.JSON[awsDocument]()
	if err != nil {
		return nil, err
	}

	var out []Range
	for _, p := range doc.Prefixes {
		prefix, err := netip.ParsePrefix(p.Prefix)
		if err != nil {
			return nil, err
		}
		out = append(out, Range{Prefix: prefix, Region: p.Region, Service: p.Service})
	}

	return out, nil
}

type googleDocument struct {
	Prefixes []struct {
		IPv4    string `json:"ipv4Prefix"`
		Service string `json:"service"`
		Scope   string `json:"scope"`
	} `json:"prefixes"`
}

func parseGoogle(res *httpclient.Response) ([]Range, error) {
	doc, err := res.JSON[googleDocument]()
	if err != nil {
		return nil, err
	}

	var out []Range
	for _, p := range doc.Prefixes {
		if p.IPv4 == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(p.IPv4)
		if err != nil {
			return nil, err
		}
		out = append(out, Range{Prefix: prefix, Region: p.Scope, Service: p.Service})
	}

	return out, nil
}

func parseCloudflare(res *httpclient.Response) ([]Range, error) {
	var out []Range
	for line := range strings.FieldsSeq(res.Text()) {
		prefix, err := netip.ParsePrefix(line)
		if err != nil {
			return nil, err
		}
		out = append(out, Range{Prefix: prefix})
	}

	return out, nil
}
