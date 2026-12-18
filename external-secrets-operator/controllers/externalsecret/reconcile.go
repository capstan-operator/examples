// Package externalsecret copies the values of a SecretStore into a Secret.
package externalsecret

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/date"

	v1 "external-secrets-operator/api/v1"
	"external-secrets-operator/services"
)

const (
	ReasonStoreMissing      = "StoreMissing"
	ReasonSecretSynced      = "SecretSynced"
	ReasonSecretSyncedError = "SecretSyncedError"
	ReasonTemplateFailed    = "TemplateFailed"
	ReasonSecretImmutable   = "SecretImmutable"
	ReasonTargetMissing     = "TargetMissing"
)

var syncs = operator.Counter("externalsecret_sync_calls_total", "Reads from the secret stores.", "namespace", "result")

// Reconcile reads the remote values and writes them into the target Secret, once per refresh interval.
func Reconcile(r *operator.Request, es *v1.ExternalSecret) *operator.Result {
	existing, err := r.Get[corev1.Secret](es.TargetName())
	if err != nil {
		return operator.Fail(err)
	}
	if existing != nil && !due(r, es) {
		return operator.RequeueAfter(remaining(r, es))
	}

	store, err := r.Get[v1.SecretStore](es.Spec.SecretStoreRef)
	if err != nil {
		return operator.Fail(err)
	}
	if store == nil {
		return operator.NotReadyf(ReasonStoreMissing, "SecretStore %s does not exist", es.Spec.SecretStoreRef)
	}

	token, err := r.Require[corev1.Secret](store.Spec.TokenSecretRef)
	if err != nil {
		return operator.Fail(err)
	}

	values, err := services.From(r).VaultFor(store, token).Read(r, es.Spec.Data, es.Spec.DataFrom)
	if err != nil {
		syncs.With(r, es.Namespace, "error").Inc()
		return operator.NotReady(ReasonSecretSyncedError, err)
	}
	syncs.With(r, es.Namespace, "ok").Inc()

	data, err := render(es.Spec.Target.Template, values)
	if err != nil {
		return operator.NotReady(ReasonTemplateFailed, err)
	}
	if existing != nil && immutable(existing) && changed(existing, data) {
		return operator.NotReadyf(ReasonSecretImmutable, "the Secret is immutable and its values changed")
	}

	if es.Spec.Target.CreationPolicy == v1.CreationMerge && existing == nil {
		return operator.NotReadyf(ReasonTargetMissing, "Secret %s does not exist", es.TargetName())
	}

	es.Status.RefreshTime = metav1.NewTime(date.Now(r))

	return write(es, targetSecret(es, data)).
		Ready(ReasonSecretSynced, "the Secret is up to date").
		RequeueAfter(es.Spec.RefreshInterval.Duration)
}

func write(es *v1.ExternalSecret, secret *corev1.Secret) *operator.Result {
	switch es.Spec.Target.CreationPolicy {
	case v1.CreationNone:
		return operator.RequeueAfter(es.Spec.RefreshInterval.Duration)
	case v1.CreationMerge:
		return operator.Patch(secret)
	case v1.CreationOrphan:
		return operator.ApplyDetached(secret)
	default:
		return operator.Apply(secret)
	}
}

func due(r *operator.Request, es *v1.ExternalSecret) bool {
	if es.Status.RefreshTime.IsZero() || r.HasSpecChanged() || !r.IsReady() {
		return true
	}

	return es.Spec.RefreshInterval.Duration > 0 && remaining(r, es) <= 0
}

func remaining(r *operator.Request, es *v1.ExternalSecret) time.Duration {
	if es.Spec.RefreshInterval.Duration == 0 {
		return 0
	}

	return es.Status.RefreshTime.Add(es.Spec.RefreshInterval.Duration).Sub(date.Now(r))
}
