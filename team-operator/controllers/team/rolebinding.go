package team

import (
	rbacv1 "k8s.io/api/rbac/v1"

	"team-operator/api/v1alpha1"
)

func roleBinding(team *v1alpha1.Team) *rbacv1.RoleBinding {
	subjects := make([]rbacv1.Subject, len(team.Spec.Members))
	for i, member := range team.Spec.Members {
		subjects[i] = rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: member}
	}

	return &rbacv1.RoleBinding{
		Name:      "members",
		Namespace: namespaceName(team.Name),
		Subjects:  subjects,
		RoleRef:   rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "edit"},
	}
}
