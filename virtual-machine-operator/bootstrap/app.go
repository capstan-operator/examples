// Package bootstrap describes the operator for the binary and for tests.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"virtual-machine-operator/commands"
	"virtual-machine-operator/controllers"
	"virtual-machine-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "virtual-machine-operator",
		Group: "compute.acme.io",

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
