// Package bootstrap builds the options that start the operator.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"postgres-operator/commands"
	"postgres-operator/controllers"
	"postgres-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "postgres-operator",
		Group: "db.acme.io",

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
