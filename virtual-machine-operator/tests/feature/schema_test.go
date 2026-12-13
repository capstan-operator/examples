package feature_test

import (
	"testing"

	v1 "virtual-machine-operator/api/v1"
	"virtual-machine-operator/tests"
	"virtual-machine-operator/tests/factory"
)

func TestZeroCPUIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.VirtualMachine(func(vm *v1.VirtualMachine) { vm.Spec.CPU = 0 }), "cpu")
}

func TestChangingTheProviderRefIsRejected(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.VirtualMachine())

	cluster.AssertUpdateRejected[v1.VirtualMachine]("web", "providerRef", func(vm *v1.VirtualMachine) { vm.Spec.ProviderRef = "other" })
}

func TestAProviderEndpointThatIsNotAnURLIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.ProviderConfig(func(c *v1.ProviderConfig) { c.Spec.Endpoint = "provider.test" }), "endpoint")
}
