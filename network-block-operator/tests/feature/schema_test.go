package feature_test

import (
	"testing"

	v1 "network-block-operator/api/v1"
	"network-block-operator/tests"
	"network-block-operator/tests/factory"
)

func withBlock(entries ...v1.Entry) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Block = entries }
}

func TestADirectionLeftOutDefaultsToIngress(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Direction = "" }))

	if got := cluster.Get[v1.NetworkBlock]("no-cloudflare").Spec.Direction; got != "ingress" {
		t.Errorf("Spec.Direction = %q, want %q", got, "ingress")
	}
}

func TestAnEntryWithBothAProviderAndACIDRIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{Provider: "aws", CIDR: "1.1.1.1/32"})), "Set either provider or cidr.")
}

func TestAnEntryWithNeitherAProviderNorACIDRIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{})), "Set either provider or cidr.")
}

func TestRegionsAndServicesWithoutAProviderAreRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{CIDR: "1.1.1.1/32", Regions: []string{"eu"}})), "Regions and services need a provider.")
	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{CIDR: "1.1.1.1/32", Services: []string{"EC2"}})), "Regions and services need a provider.")
}

func TestRegionsAndServicesWithAProviderAreAccepted(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.NetworkBlock(withBlock(v1.Entry{Provider: "aws", Regions: []string{"eu-west-1"}, Services: []string{"EC2"}})))
}

func TestAnUnknownProviderIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{Provider: "hetzner"})), "Unsupported value")
}

func TestACIDRThatIsNotIPv4IsRejected(t *testing.T) {
	cluster := tests.New(t)

	for _, cidr := range []string{"2001:db8::/32", "1.1.1.1", "1.1.1.256/32", "1.1.1.1/33", "nope"} {
		cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(v1.Entry{CIDR: cidr})), "should match")
	}
}

func TestADirectionOutsideTheListIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Direction = "sideways" }), "Unsupported value")
}

func TestABlockNeedsBetweenOneAndFiftyEntries(t *testing.T) {
	cluster := tests.New(t)
	fifty := make([]v1.Entry, 50)
	for i := range fifty {
		fifty[i] = v1.Entry{CIDR: "10.0.0.0/8"}
	}

	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock([]v1.Entry{}...)), "should have at least 1 items")
	cluster.AssertCreateRejected(factory.NetworkBlock(withBlock(append(fifty, v1.Entry{CIDR: "10.0.0.0/8"})...)), "must have at most 50 items")
	cluster.Create(factory.NetworkBlock(withBlock(fifty...)))
}
