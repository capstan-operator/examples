// Package postgres reconciles Postgres objects into a Secret, a Service and a StatefulSet.
package postgres

import (
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
)

const (
	port = 5432

	ReasonPaused           = "Paused"
	ReasonClaimsUnreadable = "ClaimsUnreadable"
)

// Reconcile applies the Secret, the Service and the StatefulSet of a Postgres.
func Reconcile(r *operator.Request, pg *v1.Postgres) *operator.Result {
	if pg.Spec.Paused {
		return operator.NotReadyf(ReasonPaused, "changes are frozen")
	}

	pg.Status.Endpoint = fmt.Sprintf("%s.%s.svc.cluster.local:%d", pg.Name, pg.Namespace, port)

	claims, err := grownClaims(r, pg)
	if err != nil {
		return operator.NotReady(ReasonClaimsUnreadable, err)
	}

	objects := []client.Object{service(pg), statefulSet(r, pg)}
	if makesOwnPassword(pg) {
		objects = append([]client.Object{secret(r, pg)}, objects...)
	}

	return operator.Apply(objects...).Patch(claims...)
}
