package feature_test

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "network-block-operator/api/v1"
	"network-block-operator/tests"
	"network-block-operator/tests/factory"
)

func labelled(name, group string) *corev1.Namespace {
	return &corev1.Namespace{Name: name, Labels: map[string]string{"group": group}}
}

func inGroup(group string) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Namespaces = map[string]string{"group": group} }
}

func block(cluster *operatortest.Cluster, group string) {
	cluster.Create(factory.NetworkBlock(inGroup(group)))
}

func TestABlockCreatesAPolicyInEverySelectedNamespaceOwnedByIt(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(labelled("owned-a", "owned"))
	cluster.Create(labelled("owned-b", "owned"))
	cluster.Create(labelled("owned-other", "else"))

	block(cluster, "owned")

	owner := cluster.Get[v1.NetworkBlock]("no-cloudflare")
	for _, ns := range []string{"owned-a", "owned-b"} {
		if p := cluster.GetIn[networkingv1.NetworkPolicy](ns, "no-cloudflare"); !metav1.IsControlledBy(p, owner) {
			t.Errorf("policy in %s is not controlled by the NetworkBlock, owners = %v", ns, p.OwnerReferences)
		}
	}
	cluster.AssertMissingIn[networkingv1.NetworkPolicy]("owned-other", "no-cloudflare")
}

func TestTheStatusCountsTheRangesAndThePoliciesAndTheBlockIsReady(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(labelled("counts-a", "counts"))
	cluster.Create(labelled("counts-b", "counts"))

	cluster.Create(factory.NetworkBlock(inGroup("counts"), func(b *v1.NetworkBlock) {
		b.Spec.Block = []v1.Entry{{CIDR: "10.0.0.0/25"}, {CIDR: "10.0.0.128/25"}, {CIDR: "1.1.1.1/32"}}
	}))

	cluster.AssertThat[v1.NetworkBlock]("no-cloudflare", "two ranges and two policies", func(b *v1.NetworkBlock) bool {
		return b.Status.Ranges == 2 && b.Status.Policies == 2
	})
	cluster.AssertCondition[v1.NetworkBlock]("no-cloudflare", "Ready", metav1.ConditionTrue)
}

func TestTheEgressPolicyExceptsTheBlockedRange(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(labelled("except-a", "except"))

	block(cluster, "except")

	p := cluster.GetIn[networkingv1.NetworkPolicy]("except-a", "no-cloudflare")
	wantTypes := []networkingv1.PolicyType{networkingv1.PolicyTypeEgress}
	if !slices.Equal(p.Spec.PolicyTypes, wantTypes) {
		t.Errorf("PolicyTypes = %v, want %v", p.Spec.PolicyTypes, wantTypes)
	}
	wantExcept := []string{"1.1.1.1/32"}
	if got := p.Spec.Egress[0].To[1].IPBlock; got == nil || !slices.Equal(got.Except, wantExcept) {
		t.Errorf("Egress[0].To[1].IPBlock = %+v, want except %v", got, wantExcept)
	}
}

func TestAPolicyIsDeletedWhenItsNamespaceLosesTheLabel(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(labelled("prune-a", "prune"))
	cluster.Create(labelled("prune-b", "prune"))
	block(cluster, "prune")
	cluster.GetIn[networkingv1.NetworkPolicy]("prune-a", "no-cloudflare")
	cluster.GetIn[networkingv1.NetworkPolicy]("prune-b", "no-cloudflare")

	cluster.Update[corev1.Namespace]("prune-a", func(ns *corev1.Namespace) { ns.Labels = nil })

	cluster.AssertMissingIn[networkingv1.NetworkPolicy]("prune-a", "no-cloudflare")
	cluster.GetIn[networkingv1.NetworkPolicy]("prune-b", "no-cloudflare")
}

func TestANewLabelledNamespaceGetsItsPolicyAtOnce(t *testing.T) {
	cluster := tests.New(t)
	block(cluster, "late")
	cluster.AssertCondition[v1.NetworkBlock]("no-cloudflare", "Ready", metav1.ConditionTrue)

	cluster.Create(labelled("late-a", "late"))

	cluster.GetIn[networkingv1.NetworkPolicy]("late-a", "no-cloudflare")
}

func TestAProviderTheCatalogCannotReachMakesTheBlockNotReadyAndKeepsTheExistingPolicies(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(labelled("down-a", "down"))
	block(cluster, "down")
	cluster.GetIn[networkingv1.NetworkPolicy]("down-a", "no-cloudflare")

	cluster.Update[v1.NetworkBlock]("no-cloudflare", func(b *v1.NetworkBlock) { b.Spec.Block = []v1.Entry{{Provider: "aws"}} })

	cluster.AssertCondition[v1.NetworkBlock]("no-cloudflare", "Ready", metav1.ConditionFalse, "ProviderUnavailable")
	cluster.GetIn[networkingv1.NetworkPolicy]("down-a", "no-cloudflare")
}
