// Package v1 holds the VirtualMachine and ProviderConfig resources of the compute.acme.io group.
package v1

import "k8s.io/apimachinery/pkg/runtime/schema"

var GroupVersion = schema.GroupVersion{Group: "compute.acme.io", Version: "v1"}
