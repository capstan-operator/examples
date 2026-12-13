package postgres

import (
	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
)

// PinImage writes the image of the registry into each new Postgres that names none.
func PinImage(r *operator.Request, pg *v1.Postgres) {
	if pg.Spec.Image == "" {
		pg.Spec.Image = registryImage(r, pg)
	}
}
