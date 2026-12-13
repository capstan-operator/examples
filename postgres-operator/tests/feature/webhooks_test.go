package feature_test

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "postgres-operator/api/v1"
	"postgres-operator/tests"
	"postgres-operator/tests/factory"
)

func TestAPostgresThatNamesAMissingPasswordSecretIsRefusedByTheAPIServer(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.PasswordSecret = "orders-password" }), "spec.passwordSecret: Secret \"orders-password\" does not exist")
}

func TestAPostgresIsAcceptedOnceItsPasswordSecretExistsAndTheOperatorMakesNoSecretOfItsOwn(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(&corev1.Secret{Name: "orders-password", Data: map[string][]byte{"password": []byte("from-the-user")}})

	cluster.Create(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.PasswordSecret = "orders-password" }))

	cluster.AssertThat[appsv1.StatefulSet]("orders", "the password from the named Secret", func(s *appsv1.StatefulSet) bool {
		for _, e := range s.Spec.Template.Spec.Containers[0].Env {
			if e.Name == "POSTGRES_PASSWORD" {
				return e.ValueFrom.SecretKeyRef.Name == "orders-password"
			}
		}

		return false
	})
	cluster.AssertMissing[corev1.Secret]("orders")
}

func TestANewPostgresIsStoredWithTheImageOfTheRegistryAndRunsIt(t *testing.T) {
	cluster := tests.New(t, operatortest.Env(map[string]string{"POSTGRES_REGISTRY": "registry.acme.io"}))

	cluster.Create(factory.Postgres())

	cluster.AssertThat[v1.Postgres]("orders", "the pinned image", func(pg *v1.Postgres) bool { return pg.Spec.Image == "registry.acme.io/postgres:17" })
	cluster.AssertThat[appsv1.StatefulSet]("orders", "the pinned image", func(s *appsv1.StatefulSet) bool {
		return s.Spec.Template.Spec.Containers[0].Image == "registry.acme.io/postgres:17"
	})
}
