// Package controllers registers the controllers of the operator.
package controllers

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "external-secrets-operator/api/v1"
	"external-secrets-operator/controllers/externalsecret"
)

// Controllers lists the controllers.
func Controllers(c *operator.Router, cfg *operator.Config) {
	c.Reconcile(externalsecret.Reconcile).
		Owns[corev1.Secret]().
		Patches[corev1.Secret]().
		Watches[corev1.Secret]().
		Watches[v1.SecretStore]().
		Finalize(externalsecret.Finalize)
}
