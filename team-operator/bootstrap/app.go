// Package bootstrap builds the options that the binary and the tests share.
package bootstrap

import (
	"github.com/capstan-operator/capstan"
	rbacv1 "k8s.io/api/rbac/v1"

	"team-operator/api/v1alpha1"
	"team-operator/commands"
	"team-operator/controllers"
	"team-operator/services"
)

// Options describes the operator. Tests build the same value.
func Options() operator.Options {
	return operator.Options{
		Name:  "team-operator",
		Group: "platform.acme.io",

		Permissions: []rbacv1.PolicyRule{{
			APIGroups:     []string{"rbac.authorization.k8s.io"},
			Resources:     []string{"clusterroles"},
			ResourceNames: []string{"edit"},
			Verbs:         []string{"bind"},
		}},

		Resources: []operator.Kind{
			operator.KindOf(v1alpha1.GroupVersion, &v1alpha1.Team{}),
		},

		Services: operator.BuildServices(services.New),

		Controllers: controllers.Controllers,
		Commands:    commands.All,
	}
}
