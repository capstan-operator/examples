package networkblock_test

import (
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/httpclienttest"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "network-block-operator/api/v1"
	"network-block-operator/catalog"
	"network-block-operator/controllers/networkblock"
	"network-block-operator/services"
	"network-block-operator/tests/factory"
)

func namespace(name string, labels map[string]string) *corev1.Namespace {
	return &corev1.Namespace{Name: name, Labels: labels}
}

func blocked() map[string]string { return map[string]string{"blocked": "yes"} }

func reconcile(t *testing.T, block *v1.NetworkBlock, cat catalog.Catalog, objs ...client.Object) *operatortest.Outcome {
	t.Helper()

	return operatortest.Reconcile(t, networkblock.Reconcile, block,
		operatortest.WithServices(&services.Services{Catalog: cat}),
		operatortest.WithObjects(objs...),
	)
}

func policies(outcome *operatortest.Outcome) map[string]*networkingv1.NetworkPolicy {
	out := map[string]*networkingv1.NetworkPolicy{}
	for _, obj := range outcome.Result.Applied() {
		if p, ok := obj.(*networkingv1.NetworkPolicy); ok {
			out[p.Namespace] = p
		}
	}

	return out
}

func cidrs(entries ...string) []v1.Entry {
	out := make([]v1.Entry, len(entries))
	for i, c := range entries {
		out[i] = v1.Entry{CIDR: c}
	}

	return out
}

func excepted(t *testing.T, p *networkingv1.NetworkPolicy) []string {
	t.Helper()
	for _, peer := range p.Spec.Egress[0].To {
		if peer.IPBlock != nil {
			return peer.IPBlock.Except
		}
	}
	t.Fatalf("policy %q has no ipBlock in egress peers %+v", p.Name, p.Spec.Egress[0].To)

	return nil
}

func prefixes(cidrs ...string) []catalog.Range {
	out := make([]catalog.Range, len(cidrs))
	for i, s := range cidrs {
		out[i] = catalog.Range{Prefix: netip.MustParsePrefix(s)}
	}

	return out
}

func TestItAppliesOneNetworkPolicyNamedAfterTheBlockInEverySelectedNamespace(t *testing.T) {
	outcome := reconcile(t, factory.NetworkBlock(), catalog.Fake{},
		namespace("a", blocked()), namespace("b", blocked()), namespace("c", map[string]string{"blocked": "no"}), namespace("d", nil))

	got := policies(outcome)

	if got["a"] == nil || got["b"] == nil || len(got) != 2 {
		t.Fatalf("policy namespaces = %v, want [a b]", slices.Sorted(maps.Keys(got)))
	}
	if got["a"].Name != "no-cloudflare" {
		t.Errorf("policy name = %q, want %q", got["a"].Name, "no-cloudflare")
	}
}

func TestItSkipsANamespaceThatIsBeingDeleted(t *testing.T) {
	gone := namespace("gone", blocked())
	gone.DeletionTimestamp = &metav1.Time{Time: time.Now()}

	got := policies(reconcile(t, factory.NetworkBlock(), catalog.Fake{}, namespace("here", blocked()), gone))

	if got["here"] == nil || len(got) != 1 {
		t.Errorf("policy namespaces = %v, want [here]", slices.Sorted(maps.Keys(got)))
	}
}

func TestEveryNamespaceIsSelectedWhenTheBlockNamesNone(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Namespaces = nil })

	got := policies(reconcile(t, block, catalog.Fake{}, namespace("a", nil), namespace("b", blocked())))

	if len(got) != 2 {
		t.Errorf("policy namespaces = %v, want [a b]", slices.Sorted(maps.Keys(got)))
	}
}

func TestTheRangesAreMergedAndNeverAnotherNamespaceNorTheClusterIsBlocked(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) {
		b.Spec.Block = cidrs("10.0.0.0/25", "10.0.0.128/25", "10.0.0.64/26", "192.168.1.7/32")
	})

	p := policies(reconcile(t, block, catalog.Fake{}, namespace("a", blocked())))["a"]

	want := []string{"10.0.0.0/24", "192.168.1.7/32"}
	if got := excepted(t, p); !slices.Equal(got, want) {
		t.Errorf("except = %v, want %v", got, want)
	}
	to := p.Spec.Egress[0].To
	if len(to) != 2 {
		t.Fatalf("len(peers) = %d, want 2: %+v", len(to), to)
	}
	if to[0].NamespaceSelector == nil || len(to[0].NamespaceSelector.MatchLabels) != 0 {
		t.Errorf("peers[0].NamespaceSelector = %+v, want an empty selector", to[0].NamespaceSelector)
	}
	if to[1].IPBlock == nil || to[1].IPBlock.CIDR != "0.0.0.0/0" {
		t.Errorf("peers[1].IPBlock = %+v, want CIDR %q", to[1].IPBlock, "0.0.0.0/0")
	}
}

func TestACIDRWithHostBitsIsMaskedToItsNetwork(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = cidrs("10.1.2.3/24") })

	p := policies(reconcile(t, block, catalog.Fake{}, namespace("a", blocked())))["a"]

	want := []string{"10.1.2.0/24"}
	if got := excepted(t, p); !slices.Equal(got, want) {
		t.Errorf("except = %v, want %v", got, want)
	}
}

func TestABlockOfTheWholeInternetKeepsOnlyTheClusterPeer(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = cidrs("0.0.0.0/0") })

	p := policies(reconcile(t, block, catalog.Fake{}, namespace("a", blocked())))["a"]

	to := p.Spec.Egress[0].To
	if len(to) != 1 {
		t.Fatalf("len(peers) = %d, want 1: %+v", len(to), to)
	}
	if to[0].NamespaceSelector == nil {
		t.Errorf("peers[0].NamespaceSelector = nil, want the cluster peer")
	}
}

func TestAProviderEntryTakesTheRangesOfTheRegionsAndServicesItNames(t *testing.T) {
	cat := catalog.Fake{"aws": {
		{Prefix: netip.MustParsePrefix("3.0.0.0/24"), Region: "eu-west-1", Service: "EC2"},
		{Prefix: netip.MustParsePrefix("4.0.0.0/24"), Region: "eu-west-1", Service: "S3"},
		{Prefix: netip.MustParsePrefix("5.0.0.0/24"), Region: "us-east-1", Service: "EC2"},
		{Prefix: netip.MustParsePrefix("2600::/32"), Region: "eu-west-1", Service: "EC2"},
	}}
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) {
		b.Spec.Block = []v1.Entry{{Provider: "aws", Regions: []string{"EU-WEST-1"}, Services: []string{"ec2"}}}
	})

	p := policies(reconcile(t, block, cat, namespace("a", blocked())))["a"]

	want := []string{"3.0.0.0/24"}
	if got := excepted(t, p); !slices.Equal(got, want) {
		t.Errorf("except = %v, want %v", got, want)
	}
}

func TestAProviderEntryWithoutFiltersTakesEveryIPv4Range(t *testing.T) {
	cat := catalog.Fake{"cloudflare": prefixes("1.0.0.0/24", "1.0.1.0/24", "2001:db8::/32")}
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "cloudflare"}, {CIDR: "9.9.9.9/32"}} })

	outcome := reconcile(t, block, cat, namespace("a", blocked()))

	want := []string{"1.0.0.0/23", "9.9.9.9/32"}
	if got := excepted(t, policies(outcome)["a"]); !slices.Equal(got, want) {
		t.Errorf("except = %v, want %v", got, want)
	}
	if block.Status.Ranges != 2 {
		t.Errorf("Status.Ranges = %d, want 2", block.Status.Ranges)
	}
	if block.Status.Policies != 1 {
		t.Errorf("Status.Policies = %d, want 1", block.Status.Policies)
	}
}

func TestTheDirectionPicksTheRulesAndThePolicyTypes(t *testing.T) {
	tests := []struct {
		name         string
		direction    string
		policyTypes  []networkingv1.PolicyType
		ingressRules int
		egressRules  int
	}{
		{"ingress", "ingress", []networkingv1.PolicyType{networkingv1.PolicyTypeIngress}, 1, 0},
		{"unset direction", "", []networkingv1.PolicyType{networkingv1.PolicyTypeIngress}, 1, 0},
		{"egress", "egress", []networkingv1.PolicyType{networkingv1.PolicyTypeEgress}, 0, 1},
		{"both", "both", []networkingv1.PolicyType{networkingv1.PolicyTypeIngress, networkingv1.PolicyTypeEgress}, 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Direction = tt.direction })

			p := policies(reconcile(t, block, catalog.Fake{}, namespace("a", blocked())))["a"]

			if !slices.Equal(p.Spec.PolicyTypes, tt.policyTypes) {
				t.Errorf("PolicyTypes with direction %q = %v, want %v", tt.direction, p.Spec.PolicyTypes, tt.policyTypes)
			}
			if got := len(p.Spec.Ingress); got != tt.ingressRules {
				t.Errorf("len(Ingress) with direction %q = %d, want %d", tt.direction, got, tt.ingressRules)
			}
			if got := len(p.Spec.Egress); got != tt.egressRules {
				t.Errorf("len(Egress) with direction %q = %d, want %d", tt.direction, got, tt.egressRules)
			}
		})
	}
}

func TestThePodSelectorOfTheBlockIsThePodSelectorOfThePolicy(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Pods = map[string]string{"app": "web"} })

	p := policies(reconcile(t, block, catalog.Fake{}, namespace("a", blocked())))["a"]

	if got := p.Spec.PodSelector.MatchLabels["app"]; got != "web" {
		t.Errorf("PodSelector.MatchLabels[%q] = %q, want %q", "app", got, "web")
	}
}

func TestMoreThanTheLimitOfRangesAppliesNothingAndPrunesNothing(t *testing.T) {
	var many []catalog.Range
	for i := range networkblock.MaxRanges + 1 {
		many = append(many, catalog.Range{Prefix: netip.MustParsePrefix(fmt.Sprintf("10.%d.%d.1/32", i/256, i%256))})
	}
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "aws"}} })

	outcome := reconcile(t, block, catalog.Fake{"aws": many}, namespace("a", blocked()))

	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	if outcome.Result.Pruning() {
		t.Errorf("Pruning() = true, want false")
	}
	if r := outcome.Result.Readiness(); r == nil || r.Ready || r.Reason != "TooManyRanges" {
		t.Errorf("Readiness() = %+v, want not ready with reason %q", r, "TooManyRanges")
	}
}

func TestTheLimitItselfIsAllowed(t *testing.T) {
	var many []catalog.Range
	for i := range networkblock.MaxRanges {
		many = append(many, catalog.Range{Prefix: netip.MustParsePrefix(fmt.Sprintf("10.%d.%d.1/32", i/256, i%256))})
	}
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "aws"}} })

	outcome := reconcile(t, block, catalog.Fake{"aws": many}, namespace("a", blocked()))

	if r := outcome.Result.Readiness(); r != nil {
		t.Errorf("Readiness() = %+v, want nil", r)
	}
	if got := len(policies(outcome)); got != 1 {
		t.Errorf("len(policies) = %d, want 1", got)
	}
}

func TestAProviderThatWasNeverFetchedIsNotReadyAndAppliesAndPrunesNothing(t *testing.T) {
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "aws"}} })
	stale := &networkingv1.NetworkPolicy{Name: "no-cloudflare", Namespace: "old"}

	outcome := operatortest.Reconcile(t, networkblock.Reconcile, block,
		operatortest.WithServices(&services.Services{Catalog: catalog.Fake{}}),
		operatortest.WithObjects(namespace("a", blocked())),
		operatortest.WithOwned(stale),
	)

	if r := outcome.Result.Readiness(); r == nil || r.Ready || r.Reason != "ProviderUnavailable" {
		t.Errorf("Readiness() = %+v, want not ready with reason %q", r, "ProviderUnavailable")
	}
	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	if got := outcome.Pruned[networkingv1.NetworkPolicy](); len(got) != 0 {
		t.Errorf("Pruned() = %v, want none", got)
	}
	if got := outcome.RequeueAfter(); got != 5*time.Minute {
		t.Errorf("RequeueAfter() = %s, want %s", got, 5*time.Minute)
	}
}

func TestAFailingProviderKeepsTheLastKnownRanges(t *testing.T) {
	httpClient, fake := operatortest.HTTP(t)
	fake.Respond("cloudflare.com/ips-v4", httpclienttest.NewSequence(
		httpclienttest.Text("1.0.0.0/24\n"),
		httpclienttest.Status(500),
	))
	providers := &catalog.Providers{HTTP: httpClient}
	block := factory.NetworkBlock(func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "cloudflare"}} })

	first := reconcile(t, block, providers, namespace("a", blocked()))
	second := reconcile(t, operator.Copy(block), providers, namespace("a", blocked()))

	fake.AssertSentCount(2)
	want := []string{"1.0.0.0/24"}
	for name, outcome := range map[string]*operatortest.Outcome{"first": first, "second": second} {
		if got := excepted(t, policies(outcome)["a"]); !slices.Equal(got, want) {
			t.Errorf("%s except = %v, want %v", name, got, want)
		}
		if r := outcome.Result.Readiness(); r != nil {
			t.Errorf("%s Readiness() = %+v, want nil", name, r)
		}
	}
}

func TestItPrunesAndNamesThePoliciesOfNamespacesThatNoLongerMatch(t *testing.T) {
	stale := &networkingv1.NetworkPolicy{Name: "no-cloudflare", Namespace: "old"}
	kept := &networkingv1.NetworkPolicy{Name: "no-cloudflare", Namespace: "a"}

	outcome := operatortest.Reconcile(t, networkblock.Reconcile, factory.NetworkBlock(),
		operatortest.WithServices(&services.Services{Catalog: catalog.Fake{}}),
		operatortest.WithObjects(namespace("a", blocked())),
		operatortest.WithOwned(stale, kept),
	)

	want := []string{"old/no-cloudflare"}
	if got := outcome.Pruned[networkingv1.NetworkPolicy](); !slices.Equal(got, want) {
		t.Errorf("Pruned() = %v, want %v", got, want)
	}
}

func TestItRefreshesEverySixHours(t *testing.T) {
	outcome := reconcile(t, factory.NetworkBlock(), catalog.Fake{})

	if got := outcome.RequeueAfter(); got != 6*time.Hour {
		t.Errorf("RequeueAfter() = %s, want %s", got, 6*time.Hour)
	}
}
