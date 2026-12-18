// Package factory builds valid resources for tests.
package factory

import (
	"k8s.io/apimachinery/pkg/api/resource"

	"team-operator/api/v1alpha1"
)

// Team returns a valid Team after applying the modifiers.
func Team(modify ...func(*v1alpha1.Team)) *v1alpha1.Team {
	team := &v1alpha1.Team{
		Name: "alpha",
		Spec: v1alpha1.TeamSpec{Members: []string{"ada@acme.io"}},
	}

	for _, m := range modify {
		m(team)
	}

	return team
}

// Named sets the name of the Team.
func Named(name string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) { team.Name = name }
}

// WithMembers replaces the members of the Team.
func WithMembers(members ...string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) { team.Spec.Members = members }
}

// WithAllowFrom sets the teams allowed to reach this one.
func WithAllowFrom(names ...string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) { team.Spec.AllowFrom = names }
}

// WithQuota sets the CPU and memory quota.
func WithQuota(cpu, memory string) func(*v1alpha1.Team) {
	return func(team *v1alpha1.Team) {
		team.Spec.Quota = v1alpha1.Quota{CPU: resource.MustParse(cpu), Memory: resource.MustParse(memory)}
	}
}
