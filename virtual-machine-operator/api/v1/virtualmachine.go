package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// VirtualMachine is a machine created by an outside provider.
type VirtualMachine struct {
	operator.Resource
	Spec   VirtualMachineSpec   `json:"spec"`
	Status VirtualMachineStatus `json:"status"`
}

func (vm *VirtualMachine) DeepCopyObject() runtime.Object { return operator.Copy(vm) }

// VirtualMachineSpec is the desired state of a VirtualMachine.
type VirtualMachineSpec struct {
	// Image is the machine image to boot.
	Image string `json:"image"`
	// CPU is the number of virtual CPUs.
	CPU int `json:"cpu"`
	// Memory is the amount of memory, such as 2Gi.
	Memory string `json:"memory"`
	// ProviderRef names the ProviderConfig to create the machine with.
	ProviderRef string `json:"providerRef"`
}

// VirtualMachineStatus is the observed state of a VirtualMachine.
type VirtualMachineStatus struct {
	// ID is the provider's identifier for the machine.
	ID string `json:"id,omitempty"`
	// Phase is the provider's state of the machine.
	Phase string `json:"phase,omitempty"`
	operator.Status
}

func (s *VirtualMachineSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Image, schema.Required()),
		schema.Field(&s.CPU, schema.Required(), schema.Min(1)),
		schema.Field(&s.Memory, schema.Required()),
		schema.Field(&s.ProviderRef, schema.Required(), schema.Immutable()),
	)
}

func (*VirtualMachine) ShortNames() []string { return []string{"vm"} }

func (*VirtualMachine) Columns() []operator.Column {
	return []operator.Column{{Name: "Phase", JSONPath: ".status.phase"}}
}

func init() {
	operator.Register(GroupVersion, &VirtualMachine{})
}
