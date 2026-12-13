// Package bootstrap builds the options that start the operator.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"static-site-operator/commands"
	"static-site-operator/controllers"
	"static-site-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "static-site-operator",
		Group: "web.acme.io",

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
