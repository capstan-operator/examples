// Package bootstrap builds the options that start the operator.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"postgres-operator/api/v1"
	"postgres-operator/commands"
	"postgres-operator/controllers"
	"postgres-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "postgres-operator",
		Group: "db.acme.io",

		Resources: []operator.Kind{
			operator.KindOf(v1.GroupVersion, &v1.Postgres{}),
		},

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
