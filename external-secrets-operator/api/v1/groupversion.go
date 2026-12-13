// Package v1 holds the ExternalSecret and SecretStore resources of the secrets.acme.io group.
package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

var GroupVersion = schema.GroupVersion{Group: "secrets.acme.io", Version: "v1"}
