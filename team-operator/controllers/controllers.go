// Package controllers registers the controllers of the operator.
package controllers

import (
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/capstan-operator/capstan"

	"team-operator/controllers/team"
)

// Controllers lists the controllers.
func Controllers(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(team.Reconcile).
		Owns[corev1.Namespace]().
		Owns[rbacv1.RoleBinding]().
		Owns[corev1.ResourceQuota]().
		Owns[networkingv1.NetworkPolicy]()
}
