package externalsecret

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "external-secrets-operator/api/v1"
)

// Finalize deletes the orphaned target Secret when the deletion policy is Delete, and releases the ExternalSecret.
func Finalize(_ *operator.Request, es *v1.ExternalSecret) *operator.Result {
	if es.Spec.Target.DeletionPolicy == "Delete" && es.Spec.Target.CreationPolicy == "Orphan" {
		return operator.Delete(&corev1.Secret{Name: es.TargetName()}).Release()
	}
	return operator.Release()
}
