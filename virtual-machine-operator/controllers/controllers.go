// Package controllers registers the controllers of the operator.
package controllers

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "virtual-machine-operator/api/v1"
	"virtual-machine-operator/controllers/virtualmachine"
)

// Controllers lists the controllers.
func Controllers(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(virtualmachine.Reconcile).
		Owns[corev1.Secret]().
		Watches[v1.ProviderConfig]().
		Watches[corev1.Secret]().
		Finalize(virtualmachine.Finalize).
		Concurrency(5)
}
