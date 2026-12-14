package team_test

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/capstan-operator/capstan/operatortest"

	"team-operator/api/v1alpha1"
	"team-operator/controllers/team"
	"team-operator/tests/factory"
)

func reconcile(t *testing.T, modify ...func(*v1alpha1.Team)) (*v1alpha1.Team, *operatortest.Outcome) {
	t.Helper()
	subject := factory.Team(modify...)

	return subject, operatortest.Reconcile(t, team.Reconcile, subject)
}

func TestATeamGetsANamespaceNamedAfterItAndSaysSoInItsStatus(t *testing.T) {
	subject, outcome := reconcile(t)

	outcome.Applied[corev1.Namespace]("team-alpha")
	if subject.Status.Namespace != "team-alpha" {
		t.Errorf("Status.Namespace = %q, want %q", subject.Status.Namespace, "team-alpha")
	}
}

func TestEveryMemberGetsTheEditClusterRoleInTheTeamNamespace(t *testing.T) {
	_, outcome := reconcile(t, func(team *v1alpha1.Team) { team.Spec.Members = []string{"ada@acme.io", "grace@acme.io"} })

	binding := outcome.Applied[rbacv1.RoleBinding]("members")
	var users []string
	for _, s := range binding.Subjects {
		users = append(users, s.Kind+":"+s.Name)
	}
	if binding.Namespace != "team-alpha" || binding.RoleRef.Kind != "ClusterRole" || binding.RoleRef.Name != "edit" {
		t.Errorf("binding = %s/%+v, want ClusterRole edit in team-alpha", binding.Namespace, binding.RoleRef)
	}
	if want := []string{"User:ada@acme.io", "User:grace@acme.io"}; len(users) != 2 || users[0] != want[0] || users[1] != want[1] {
		t.Errorf("subjects = %v, want %v", users, want)
	}
}

func TestTheQuotaLimitsCPUAndMemoryInTheTeamNamespace(t *testing.T) {
	_, outcome := reconcile(t, func(team *v1alpha1.Team) {
		team.Spec.Quota = v1alpha1.Quota{CPU: resource.MustParse("2"), Memory: resource.MustParse("512Mi")}
	})

	quota := outcome.Applied[corev1.ResourceQuota]("limits")
	cpu, memory := quota.Spec.Hard[corev1.ResourceLimitsCPU], quota.Spec.Hard[corev1.ResourceLimitsMemory]
	if quota.Namespace != "team-alpha" || cpu.String() != "2" || memory.String() != "512Mi" {
		t.Errorf("quota = %s %v, want limits.cpu 2 and limits.memory 512Mi in team-alpha", quota.Namespace, quota.Spec.Hard)
	}
}

func TestWithoutAllowFromTheNetworkPolicyOnlyLetsTheOwnNamespaceIn(t *testing.T) {
	_, outcome := reconcile(t)

	policy := outcome.Applied[networkingv1.NetworkPolicy]("ingress")
	peers := policy.Spec.Ingress[0].From
	if len(peers) != 1 || peers[0].NamespaceSelector != nil || peers[0].PodSelector == nil {
		t.Errorf("peers = %+v, want one pod selector and no namespace selector", peers)
	}
	if got := policy.Spec.PolicyTypes; len(got) != 1 || got[0] != networkingv1.PolicyTypeIngress {
		t.Errorf("PolicyTypes = %v, want [Ingress]", got)
	}
}

func TestEachTeamInAllowFromGetsTheNamespaceOfThatTeamInTheNetworkPolicy(t *testing.T) {
	_, outcome := reconcile(t, func(team *v1alpha1.Team) { team.Spec.AllowFrom = []string{"beta", "gamma"} })

	peers := outcome.Applied[networkingv1.NetworkPolicy]("ingress").Spec.Ingress[0].From
	var allowed []string
	for _, p := range peers[1:] {
		allowed = append(allowed, p.NamespaceSelector.MatchLabels[corev1.LabelMetadataName])
	}
	if len(allowed) != 2 || allowed[0] != "team-beta" || allowed[1] != "team-gamma" {
		t.Errorf("allowed namespaces = %v, want [team-beta team-gamma]", allowed)
	}
}
