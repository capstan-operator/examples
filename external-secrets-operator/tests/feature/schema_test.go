package feature_test

import (
	"testing"
	"time"

	v1 "external-secrets-operator/api/v1"
	"external-secrets-operator/tests"
	"external-secrets-operator/tests/factory"
)

func TestAnEmptyTargetGetsTheDefaults(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.ExternalSecret())

	es := cluster.Get[v1.ExternalSecret]("orders")

	target := es.Spec.Target
	if target.CreationPolicy != "Owner" {
		t.Errorf("Spec.Target.CreationPolicy = %q, want %q", target.CreationPolicy, "Owner")
	}
	if target.DeletionPolicy != "Retain" {
		t.Errorf("Spec.Target.DeletionPolicy = %q, want %q", target.DeletionPolicy, "Retain")
	}
	if got := es.Spec.RefreshInterval.Duration; got != time.Hour {
		t.Errorf("Spec.RefreshInterval = %s, want %s", got, time.Hour)
	}
}

func TestWithoutDataOrDataFromIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Data = nil }), "data or dataFrom is required")
}

func TestAnUnknownCreationPolicyIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Target.CreationPolicy = "Steal" }), "creationPolicy")
}

func TestADataEntryWithoutPropertyIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Data[0].RemoteRef.Property = "" }), "property")
}

func TestAStoreServerThatIsNotAnURLIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.SecretStore(func(s *v1.SecretStore) { s.Spec.Server = "vault.test" }), "server")
}
