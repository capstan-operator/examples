// Package team gives a Team a namespace, a role binding, a quota and a network policy.
package team

import (
	"github.com/capstan-operator/capstan"

	"team-operator/api/v1alpha1"
)

func Reconcile(r *operator.Request, team *v1alpha1.Team) *operator.Result {
	team.Status.Namespace = namespaceName(team.Name)

	return operator.Apply(
		namespace(team),
		roleBinding(team),
		resourceQuota(team),
		networkPolicy(team),
	)
}
