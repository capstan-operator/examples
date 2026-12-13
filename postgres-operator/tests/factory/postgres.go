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
