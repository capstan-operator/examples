package catalog_test

import (
	"errors"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclienttest"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "network-block-operator/api/v1"
	"network-block-operator/catalog"
	"network-block-operator/tests/factory"
)

const awsDocument = `{"syncToken":"1","prefixes":[
 {"ip_prefix":"3.5.140.0/22","region":"ap-northeast-2","service":"AMAZON","network_border_group":"ap-northeast-2"},
 {"ip_prefix":"13.34.0.0/16","region":"us-east-1","service":"EC2"}],
 "ipv6_prefixes":[{"ipv6_prefix":"2600:1f00::/40","region":"us-east-1","service":"EC2"}]}`

const googleDocument = `{"prefixes":[
 {"ipv4Prefix":"34.80.0.0/15","service":"Google Cloud","scope":"asia-east1"},
 {"ipv6Prefix":"2600:1900::/35","service":"Google Cloud","scope":"us-central1"}]}`

var noon = time.Date(2026, time.December, 18, 12, 0, 0, 0, time.UTC)

func providers(t *testing.T) (*catalog.Providers, *httpclienttest.Fake) {
	t.Helper()
	client, fake := operatortest.HTTP(t)

	return catalog.NewProviders(client), fake
}

func rangesAt(t *testing.T, at time.Time, p *catalog.Providers, provider string) ([]catalog.Range, error) {
	t.Helper()
	var ranges []catalog.Range
	var err error
	operatortest.Reconcile(t, func(r *operator.Request, _ *v1.NetworkBlock) *operator.Result {
		ranges, err = p.Ranges(r, provider)

		return operator.Apply()
	}, factory.NetworkBlock(), operatortest.WithNow(at))

	return ranges, err
}

func TestAWSRangesComeWithTheirRegionAndServiceAndWithoutIPv6(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("ip-ranges.amazonaws.com/ip-ranges.json", httpclienttest.Text(awsDocument))

	got, err := rangesAt(t, noon, p, "aws")

	want := []catalog.Range{
		{Prefix: netip.MustParsePrefix("3.5.140.0/22"), Region: "ap-northeast-2", Service: "AMAZON"},
		{Prefix: netip.MustParsePrefix("13.34.0.0/16"), Region: "us-east-1", Service: "EC2"},
	}
	if err != nil {
		t.Fatalf("Ranges(%q) error = %v", "aws", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Ranges(%q) = %v, want %v", "aws", got, want)
	}
}

func TestGoogleRangesTakeTheScopeAsRegionAndSkipIPv6(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("gstatic.com/ipranges/cloud.json", httpclienttest.Text(googleDocument))

	got, err := rangesAt(t, noon, p, "google")

	want := []catalog.Range{
		{Prefix: netip.MustParsePrefix("34.80.0.0/15"), Region: "asia-east1", Service: "Google Cloud"},
	}
	if err != nil {
		t.Fatalf("Ranges(%q) error = %v", "google", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Ranges(%q) = %v, want %v", "google", got, want)
	}
}

func TestCloudflareRangesAreOnePrefixPerLine(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.Text("173.245.48.0/20\n103.21.244.0/22\n"))

	got, err := rangesAt(t, noon, p, "cloudflare")

	want := []catalog.Range{
		{Prefix: netip.MustParsePrefix("173.245.48.0/20")},
		{Prefix: netip.MustParsePrefix("103.21.244.0/22")},
	}
	if err != nil {
		t.Fatalf("Ranges(%q) error = %v", "cloudflare", err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Ranges(%q) = %v, want %v", "cloudflare", got, want)
	}
}

func TestRangesWithinTheMaxAgeAreNotFetchedAgain(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.Text("1.0.0.0/24"))

	for range 3 {
		if _, err := rangesAt(t, noon, p, "cloudflare"); err != nil {
			t.Fatalf("Ranges(%q) error = %v", "cloudflare", err)
		}
	}

	fake.AssertSentCount(1)
}

func TestRangesOlderThanTheMaxAgeAreFetchedAgain(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.Text("1.0.0.0/24"))

	for call := range 2 {
		if _, err := rangesAt(t, noon.Add(time.Duration(call)*2*time.Hour), p, "cloudflare"); err != nil {
			t.Fatalf("Ranges(%q) error = %v", "cloudflare", err)
		}
	}

	fake.AssertSentCount(2)
}

func TestAFailedFetchServesTheLastKnownRanges(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.NewSequence(
		httpclienttest.Text("1.0.0.0/24"),
		httpclienttest.Status(503),
		httpclienttest.FailedConnection(),
		httpclienttest.Text("not a prefix"),
	))
	want := []catalog.Range{{Prefix: netip.MustParsePrefix("1.0.0.0/24")}}

	for call := range 4 {
		got, err := rangesAt(t, noon.Add(time.Duration(call)*2*time.Hour), p, "cloudflare")
		if err != nil {
			t.Fatalf("Ranges(%q) call %d error = %v", "cloudflare", call, err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("Ranges(%q) call %d = %v, want %v", "cloudflare", call, got, want)
		}
	}
}

func TestAProviderThatNeverAnsweredIsUnavailable(t *testing.T) {
	p, fake := providers(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.Status(500))

	_, err := rangesAt(t, noon, p, "cloudflare")

	if !errors.Is(err, catalog.ErrUnavailable) {
		t.Errorf("Ranges(%q) error = %v, want %v", "cloudflare", err, catalog.ErrUnavailable)
	}
}

func TestAnUnknownProviderIsUnavailableAndSendsNothing(t *testing.T) {
	p, fake := providers(t)

	_, err := rangesAt(t, noon, p, "hetzner")

	if !errors.Is(err, catalog.ErrUnavailable) {
		t.Errorf("Ranges(%q) error = %v, want %v", "hetzner", err, catalog.ErrUnavailable)
	}
	fake.AssertNothingSent()
}

func TestTheFakeCatalogFailsForAProviderItDoesNotKnow(t *testing.T) {
	_, err := (catalog.Fake{}).Ranges(t.Context(), "aws")

	if !errors.Is(err, catalog.ErrUnavailable) {
		t.Errorf("Fake.Ranges(%q) error = %v, want %v", "aws", err, catalog.ErrUnavailable)
	}
}
