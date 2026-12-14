package team

import (
	corev1 "k8s.io/api/core/v1"

	"team-operator/api/v1alpha1"
)

func resourceQuota(team *v1alpha1.Team) *corev1.ResourceQuota {
	return &corev1.ResourceQuota{
		Name:      "limits",
		Namespace: namespaceName(team.Name),
		Spec: corev1.ResourceQuotaSpec{Hard: corev1.ResourceList{
			corev1.ResourceLimitsCPU:    team.Spec.Quota.CPU,
			corev1.ResourceLimitsMemory: team.Spec.Quota.Memory,
		}},
	}
}
