package postgres

import (
	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
)

// RequirePasswordSecret refuses a Postgres whose password Secret does not exist.
func RequirePasswordSecret(r *operator.Request, pg, old *v1.Postgres) error {
	if pg.Spec.PasswordSecret == "" || r.Exists[corev1.Secret](pg.Spec.PasswordSecret) {
		return nil
	}

	return operator.Invalid("spec.passwordSecret", "Secret %q does not exist", pg.Spec.PasswordSecret)
}
