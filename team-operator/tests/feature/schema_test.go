package feature_test

import (
	"strings"
	"testing"

	"team-operator/api/v1alpha1"
	"team-operator/tests"
	"team-operator/tests/factory"
)

func withAllowFrom(names ...string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) { team.Spec.AllowFrom = names }
}

func TestAQuotaLeftOutDefaultsToFourCPUsAndEightGiOfMemory(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Team())

	quota := cluster.Get[v1alpha1.Team]("alpha").Spec.Quota
	if quota.CPU.String() != "4" || quota.Memory.String() != "8Gi" {
		t.Errorf("Spec.Quota = cpu %s, memory %s, want 4 and 8Gi", quota.CPU.String(), quota.Memory.String())
	}
}

func TestATeamWithoutMembersIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Team(func(team *v1alpha1.Team) { team.Spec.Members = nil }), "members")
	cluster.AssertCreateRejected(factory.Team(func(team *v1alpha1.Team) { team.Spec.Members = []string{} }), "members")
}

func TestAnEmptyMemberNameIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Team(func(team *v1alpha1.Team) { team.Spec.Members = []string{""} }), "members[0]")
}

func TestANameThatCannotBeANamespaceLabelIsRejected(t *testing.T) {
	cluster := tests.New(t)

	for _, name := range []string{"has.dot", strings.Repeat("a", 58)} {
		cluster.AssertCreateRejected(factory.Team(func(team *v1alpha1.Team) { team.Name = name }), "The name must be a DNS label")
	}
}

func TestAnAllowFromEntryThatIsNotATeamNameIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Team(withAllowFrom("Beta Team")), "allowFrom[0]")
}
