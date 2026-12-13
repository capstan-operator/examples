// Package v1 holds the NetworkBlock resource of the net.acme.io group.
package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

var GroupVersion = schema.GroupVersion{Group: "net.acme.io", Version: "v1"}
