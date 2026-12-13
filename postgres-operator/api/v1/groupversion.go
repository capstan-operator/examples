// Package v1 holds the Postgres resource of the db.acme.io group.
package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

var GroupVersion = schema.GroupVersion{Group: "db.acme.io", Version: "v1"}
