package postgres_test

import (
	"errors"
	"testing"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
	"postgres-operator/controllers/postgres"
	"postgres-operator/services"
	"postgres-operator/tests/factory"
)

func TestAPostgresThatNamesAMissingPasswordSecretIsRefusedOnThatField(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.PasswordSecret = "orders-password" })
	request := operator.NewRequest(pg).Reading()

	err := postgres.RequirePasswordSecret(request, pg, nil)

	var invalid *operator.FieldError
	if !errors.As(err, &invalid) {
		t.Fatalf("RequirePasswordSecret() error = %v, want a *operator.FieldError", err)
	}
	if got, want := invalid.Field, "spec.passwordSecret"; got != want {
		t.Errorf("FieldError.Field = %q, want %q", got, want)
	}
	if got, want := invalid.Message, `Secret "orders-password" does not exist`; got != want {
		t.Errorf("FieldError.Message = %q, want %q", got, want)
	}
}

func TestAPostgresThatNamesAnExistingPasswordSecretIsAccepted(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.PasswordSecret = "orders-password" })
	request := operator.NewRequest(pg).Reading(&corev1.Secret{Name: "orders-password", Namespace: pg.Namespace})

	if err := postgres.RequirePasswordSecret(request, pg, nil); err != nil {
		t.Errorf("RequirePasswordSecret() = %v, want nil", err)
	}
}

func TestAPostgresThatNamesNoPasswordSecretIsAccepted(t *testing.T) {
	pg := factory.Postgres()

	if err := postgres.RequirePasswordSecret(operator.NewRequest(pg).Reading(), pg, nil); err != nil {
		t.Errorf("RequirePasswordSecret() = %v, want nil", err)
	}
}

func pinned(t *testing.T, registry string, pg *v1.Postgres) string {
	t.Helper()
	ctx := operator.WithServices(t.Context(), &services.Services{Registry: registry})
	postgres.PinImage(operator.NewRequestWithContext(ctx, pg), pg)

	return pg.Spec.Image
}

func TestPinImageWritesTheImageOfTheRegistryAndTheVersion(t *testing.T) {
	if got, want := pinned(t, "registry.acme.io/", factory.Postgres()), "registry.acme.io/postgres:17"; got != want {
		t.Errorf("PinImage image = %q, want %q", got, want)
	}
}

func TestPinImageLeavesAnImageTheUserChoseAlone(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Image = "mirror.local/pg:17.2" })

	if got, want := pinned(t, "registry.acme.io", pg), "mirror.local/pg:17.2"; got != want {
		t.Errorf("PinImage image = %q, want %q", got, want)
	}
}
