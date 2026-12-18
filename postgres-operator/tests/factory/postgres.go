// Package factory builds valid Postgres objects for tests.
package factory

import (
	"k8s.io/apimachinery/pkg/api/resource"

	v1 "postgres-operator/api/v1"
)

// Postgres returns a valid Postgres after applying the modifiers.
func Postgres(modify ...func(*v1.Postgres)) *v1.Postgres {
	pg := &v1.Postgres{
		Name: "orders",
		Spec: v1.PostgresSpec{
			Version:  "17",
			Storage:  resource.MustParse("10Gi"),
			Replicas: 1,
			Database: "app",
		},
	}

	for _, m := range modify {
		m(pg)
	}

	return pg
}

// Named sets the name of the Postgres.
func Named(name string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Name = name }
}

// InNamespace sets the namespace of the Postgres.
func InNamespace(namespace string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Namespace = namespace }
}

// WithStorage sets the size of the data volume.
func WithStorage(size string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Storage = resource.MustParse(size) }
}

// WithReplicas sets the number of pods.
func WithReplicas(replicas int32) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Replicas = replicas }
}

// WithVersion sets the PostgreSQL major version.
func WithVersion(version string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Version = version }
}

// WithDatabase sets the name of the first database.
func WithDatabase(database string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Database = database }
}

// WithImage sets the container image.
func WithImage(image string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Image = image }
}

// WithPasswordSecret names the Secret that holds the password.
func WithPasswordSecret(name string) func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.PasswordSecret = name }
}

// Paused freezes the Postgres.
func Paused() func(*v1.Postgres) {
	return func(pg *v1.Postgres) { pg.Spec.Paused = true }
}
