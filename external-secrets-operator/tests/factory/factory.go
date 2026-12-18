// Package factory builds valid resources for tests.
package factory

import (
	corev1 "k8s.io/api/core/v1"

	v1 "external-secrets-operator/api/v1"
)

// SecretStore returns a valid SecretStore after applying the modifiers.
func SecretStore(modify ...func(*v1.SecretStore)) *v1.SecretStore {
	store := &v1.SecretStore{
		Name: "vault",
		Spec: v1.SecretStoreSpec{Server: "https://vault.test", TokenSecretRef: "vault-token"},
	}
	for _, m := range modify {
		m(store)
	}

	return store
}

// TokenSecret returns the Secret that the SecretStore from SecretStore names.
func TokenSecret() *corev1.Secret {
	return &corev1.Secret{
		Name:       "vault-token",
		StringData: map[string]string{v1.TokenKey: "root"},
	}
}

// ExternalSecret returns a valid ExternalSecret after applying the modifiers.
func ExternalSecret(modify ...func(*v1.ExternalSecret)) *v1.ExternalSecret {
	es := &v1.ExternalSecret{
		Name: "orders",
		Spec: v1.ExternalSecretSpec{
			SecretStoreRef: "vault",
			Data: []v1.Data{{
				SecretKey: "password",
				RemoteRef: v1.RemoteRef{Key: "db", Property: "password"},
			}},
		},
	}
	for _, m := range modify {
		m(es)
	}

	return es
}

// WithCreationPolicy sets who owns the target Secret.
func WithCreationPolicy(policy v1.CreationPolicy) func(*v1.ExternalSecret) {
	return func(es *v1.ExternalSecret) { es.Spec.Target.CreationPolicy = policy }
}

// WithDeletionPolicy sets what happens to the target Secret on deletion.
func WithDeletionPolicy(policy v1.DeletionPolicy) func(*v1.ExternalSecret) {
	return func(es *v1.ExternalSecret) { es.Spec.Target.DeletionPolicy = policy }
}

// WithTemplate renders the keys of the target Secret from the remote values.
func WithTemplate(template map[string]string) func(*v1.ExternalSecret) {
	return func(es *v1.ExternalSecret) { es.Spec.Target.Template = template }
}

// WithImmutableTarget makes the target Secret immutable.
func WithImmutableTarget() func(*v1.ExternalSecret) {
	return func(es *v1.ExternalSecret) { es.Spec.Target.Immutable = true }
}

// WithDataFrom copies every property of the remote values.
func WithDataFrom(refs ...v1.RemoteRef) func(*v1.ExternalSecret) {
	return func(es *v1.ExternalSecret) {
		es.Spec.Data = nil
		es.Spec.DataFrom = refs
	}
}
