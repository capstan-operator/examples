package team

import (
	corev1 "k8s.io/api/core/v1"

	"team-operator/api/v1alpha1"
)

func namespaceName(team string) string { return "team-" + team }

func namespace(team *v1alpha1.Team) *corev1.Namespace {
	return &corev1.Namespace{Name: namespaceName(team.Name)}
}
