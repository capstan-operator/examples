// Package bootstrap describes the operator for the binary and for tests.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"virtual-machine-operator/api/v1"
	"virtual-machine-operator/commands"
	"virtual-machine-operator/controllers"
	"virtual-machine-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "virtual-machine-operator",
		Group: "compute.acme.io",

		Resources: []operator.Kind{
			operator.KindOf(v1.GroupVersion, &v1.ProviderConfig{}),
			operator.KindOf(v1.GroupVersion, &v1.VirtualMachine{}),
		},

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
