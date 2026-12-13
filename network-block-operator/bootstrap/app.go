// Package bootstrap describes the operator for the binary and for tests.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"network-block-operator/commands"
	"network-block-operator/controllers"
	"network-block-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "network-block-operator",
		Group: "net.acme.io",

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
