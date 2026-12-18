// Package controllers registers the controllers of the operator.
package controllers

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"
	"postgres-operator/controllers/postgres"
)

// All lists the controllers.
func All(c *operator.Router, _ *operator.Config) {
	c.Reconcile(postgres.Reconcile).
		Owns[appsv1.StatefulSet]().
		Owns[corev1.Service]().
		Owns[corev1.Secret]().
		Patches[corev1.PersistentVolumeClaim]().
		Watches[corev1.PersistentVolumeClaim]()
	c.Mutate(postgres.PinImage)
	c.Validate(postgres.RequirePasswordSecret)
}
