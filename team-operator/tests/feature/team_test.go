package feature_test

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"team-operator/api/v1alpha1"
	"team-operator/tests"
	"team-operator/tests/factory"
)

func named(name string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) { team.Name = name }
}

func TestATeamCreatesItsFourObjectsOwnedByIt(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Team(named("owner")))

	team := cluster.Get[v1alpha1.Team]("owner")
	owned := map[string]metav1.Object{
		"Namespace":     cluster.Get[corev1.Namespace]("team-owner"),
		"RoleBinding":   cluster.GetIn[rbacv1.RoleBinding]("team-owner", "members"),
		"ResourceQuota": cluster.GetIn[corev1.ResourceQuota]("team-owner", "limits"),
		"NetworkPolicy": cluster.GetIn[networkingv1.NetworkPolicy]("team-owner", "ingress"),
	}
	for kind, obj := range owned {
		if !metav1.IsControlledBy(obj, team) {
			t.Errorf("%s is not controlled by the Team, owners = %v", kind, obj.GetOwnerReferences())
		}
	}
}

func TestTheTeamIsReadyAndNamesItsNamespace(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Team(named("ready")))

	cluster.AssertCondition[v1alpha1.Team]("ready", "Ready", metav1.ConditionTrue)
	cluster.AssertThat[v1alpha1.Team]("ready", "status.namespace team-ready", func(team *v1alpha1.Team) bool {
		return team.Status.Namespace == "team-ready"
	})
}

func TestChangingTheMembersAndTheQuotaUpdatesTheObjects(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Team(named("changing")))
	cluster.AssertCondition[v1alpha1.Team]("changing", "Ready", metav1.ConditionTrue)

	cluster.Update[v1alpha1.Team]("changing", func(team *v1alpha1.Team) {
		team.Spec.Members = []string{"grace@acme.io"}
		team.Spec.Quota.CPU = resource.MustParse("2")
	})

	cluster.AssertThat[v1alpha1.Team]("changing", "the update reconciled", func(team *v1alpha1.Team) bool {
		return team.Status.ObservedGeneration == team.Generation && team.Generation > 1
	})
	binding := cluster.GetIn[rbacv1.RoleBinding]("team-changing", "members")
	quota := cluster.GetIn[corev1.ResourceQuota]("team-changing", "limits")
	cpu := quota.Spec.Hard[corev1.ResourceLimitsCPU]
	if len(binding.Subjects) != 1 || binding.Subjects[0].Name != "grace@acme.io" || cpu.String() != "2" {
		t.Errorf("subjects = %v, limits.cpu = %s, want only grace@acme.io and 2", binding.Subjects, cpu.String())
	}
}
