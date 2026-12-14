// Package factory builds valid resources for tests.
package factory

import "team-operator/api/v1alpha1"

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
