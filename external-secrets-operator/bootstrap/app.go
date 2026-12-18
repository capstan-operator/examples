// Package bootstrap describes the operator for the binary and for tests.
package bootstrap

import (
	"github.com/capstan-operator/capstan"

	"external-secrets-operator/api/v1"
	"external-secrets-operator/commands"
	"external-secrets-operator/controllers"
	"external-secrets-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "external-secrets-operator",
		Group: "secrets.acme.io",

		Resources: []operator.Kind{
			operator.KindOf(v1.GroupVersion, &v1.ExternalSecret{}),
			operator.KindOf(v1.GroupVersion, &v1.SecretStore{}),
		},

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
