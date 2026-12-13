// Package controllers registers the controllers of the operator.
package controllers

import (
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"

	"github.com/capstan-operator/capstan"

	"network-block-operator/controllers/networkblock"
)

// Controllers lists the controllers.
func Controllers(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(networkblock.Reconcile).
		Owns[networkingv1.NetworkPolicy]().
		Watches[corev1.Namespace]()
}
