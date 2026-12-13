package feature_test

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/httpclienttest"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "external-secrets-operator/api/v1"
	"external-secrets-operator/tests"
	"external-secrets-operator/tests/factory"
)

func password(value string) httpclienttest.Response {
	return httpclienttest.JSON(map[string]any{"data": map[string]string{"password": value}})
}

func booted(t *testing.T, answer httpclienttest.Answer) (*operatortest.Cluster, *httpclienttest.Fake) {
	t.Helper()
	client, fake := operatortest.HTTP(t)
	fake.Respond("vault.test/v1/db", answer)

	return tests.New(t, operatortest.WithHTTP(client)), fake
}

func trigger(cluster *operatortest.Cluster, marker string) {
	cluster.Update[v1.ExternalSecret]("orders", func(es *v1.ExternalSecret) {
		es.Annotations = map[string]string{"test/reconcile": marker}
	})
}

func TestTheSecretHoldsTheRemoteValuesAndIsOwned(t *testing.T) {
	cluster, fake := booted(t, password("s3cret"))

	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret())

	cluster.AssertThat[corev1.Secret]("orders", "holds the password and is owned", func(s *corev1.Secret) bool {
		return string(s.Data["password"]) == "s3cret" && len(s.OwnerReferences) == 1
	})
	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionTrue, "SecretSynced")
	fake.AssertSent(func(req *httpclienttest.Request) bool { return req.HasHeader("Authorization", "Bearer root") })
}

func TestTheValuesAreReadAgainAfterTheInterval(t *testing.T) {
	cluster, _ := booted(t, httpclienttest.NewSequence(password("old")).WhenEmpty(password("new")))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret())
	cluster.AssertThat[corev1.Secret]("orders", "holds the old password", func(s *corev1.Secret) bool {
		return string(s.Data["password"]) == "old"
	})

	cluster.Travel(61 * time.Minute)

	cluster.AssertThat[corev1.Secret]("orders", "holds the new password", func(s *corev1.Secret) bool {
		return string(s.Data["password"]) == "new"
	})
}

func TestTheValuesAreNotReadAgainBeforeTheInterval(t *testing.T) {
	cluster, fake := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret())
	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionTrue, "SecretSynced")

	trigger(cluster, "one")
	cluster.AssertThat[v1.ExternalSecret]("orders", "has the marker", func(es *v1.ExternalSecret) bool {
		return es.Annotations["test/reconcile"] == "one"
	})

	fake.AssertSentCount(1)
}

func TestAMissingStoreIsNotReady(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))

	cluster.Create(factory.ExternalSecret())

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "StoreMissing")
}

func TestAMissingTokenSecretIsNotReady(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.SecretStore())

	cluster.Create(factory.ExternalSecret())

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "SecretMissing")
}

func TestAStoreCreatedLaterMakesTheSecretReady(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.ExternalSecret())
	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "StoreMissing")

	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionTrue, "SecretSynced")
}

func TestAnErrorFromTheStoreIsNotReady(t *testing.T) {
	cluster, _ := booted(t, httpclienttest.Status(500))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())

	cluster.Create(factory.ExternalSecret())

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "SecretSyncedError")
	cluster.AssertMissing[corev1.Secret]("orders")
}

func TestMergeNeverCreatesTheSecret(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())

	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Target.CreationPolicy = "Merge" }))

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "SecretMissing")
	cluster.AssertMissing[corev1.Secret]("orders")
}

func TestMergeAddsTheRemoteValuesToAnExistingSecret(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(&corev1.Secret{Name: "orders", StringData: map[string]string{"user": "app"}})

	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Target.CreationPolicy = "Merge" }))

	cluster.AssertThat[corev1.Secret]("orders", "holds both keys", func(s *corev1.Secret) bool {
		return string(s.Data["password"]) == "s3cret" && string(s.Data["user"]) == "app"
	})
}

func TestATemplateRendersTheKeysFromTheRemoteValues(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())

	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) {
		es.Spec.Target.Template = map[string]string{"url": "postgres://app:{{ .password }}@db"}
	}))

	cluster.AssertThat[corev1.Secret]("orders", "holds the rendered url only", func(s *corev1.Secret) bool {
		return string(s.Data["url"]) == "postgres://app:s3cret@db" && len(s.Data) == 1
	})
}

func TestDataFromCopiesEveryPropertyOfTheRemoteValue(t *testing.T) {
	cluster, _ := booted(t, httpclienttest.JSON(map[string]any{"data": map[string]string{"user": "app", "password": "s3cret"}}))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())

	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) {
		es.Spec.Data = nil
		es.Spec.DataFrom = []v1.RemoteRef{{Key: "db"}}
	}))

	cluster.AssertThat[corev1.Secret]("orders", "holds every property", func(s *corev1.Secret) bool {
		return string(s.Data["password"]) == "s3cret" && string(s.Data["user"]) == "app"
	})
}

func TestAnImmutableSecretIsNotOverwrittenWithOtherValues(t *testing.T) {
	cluster, _ := booted(t, httpclienttest.NewSequence(password("old")).WhenEmpty(password("new")))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Target.Immutable = true }))
	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionTrue, "SecretSynced")

	cluster.Travel(61 * time.Minute)

	cluster.AssertCondition[v1.ExternalSecret]("orders", "Ready", metav1.ConditionFalse, "SecretImmutable")
}

func TestDeletingAnOrphanedSecretWithDeletionPolicyDeleteRemovesIt(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) {
		es.Spec.Target.CreationPolicy = "Orphan"
		es.Spec.Target.DeletionPolicy = "Delete"
	}))
	cluster.AssertExists[corev1.Secret]("orders")

	cluster.Delete[v1.ExternalSecret]("orders")

	cluster.AssertMissing[v1.ExternalSecret]("orders")
	cluster.AssertMissing[corev1.Secret]("orders")
}

func TestDeletingAnOrphanedSecretWithDeletionPolicyRetainKeepsIt(t *testing.T) {
	cluster, _ := booted(t, password("s3cret"))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.SecretStore())
	cluster.Create(factory.ExternalSecret(func(es *v1.ExternalSecret) { es.Spec.Target.CreationPolicy = "Orphan" }))
	cluster.AssertExists[corev1.Secret]("orders")

	cluster.Delete[v1.ExternalSecret]("orders")

	cluster.AssertMissing[v1.ExternalSecret]("orders")
	cluster.AssertExists[corev1.Secret]("orders")
}
