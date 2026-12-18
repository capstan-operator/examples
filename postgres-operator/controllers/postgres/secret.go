package postgres

import (
	"crypto/rand"
	"encoding/base32"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
)

const passwordKey = "password"

func makesOwnPassword(pg *v1.Postgres) bool { return pg.Spec.PasswordSecret == "" }

func secret(r *operator.Request, _ *v1.Postgres) *corev1.Secret {
	password := []byte(newPassword())
	if existing := r.Owned[corev1.Secret](); existing != nil && len(existing.Data[passwordKey]) > 0 {
		password = existing.Data[passwordKey]
	}

	return &corev1.Secret{Data: map[string][]byte{passwordKey: password}}
}

func newPassword() string {
	raw := make([]byte, 20)
	rand.Read(raw)

	return base32.StdEncoding.EncodeToString(raw)
}

func passwordSecretName(pg *v1.Postgres) string {
	if pg.Spec.PasswordSecret != "" {
		return pg.Spec.PasswordSecret
	}

	return pg.Name
}
