// Package controllers registers the controllers of the operator.
package controllers

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"

	"github.com/capstan-operator/capstan"

	"static-site-operator/controllers/staticsite"
)

// Controllers lists the controllers.
func Controllers(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(staticsite.Reconcile).
		Owns[appsv1.Deployment]().
		Owns[corev1.Service]().
		Owns[networkingv1.Ingress]()
}
