// Package virtualmachine keeps a machine at the provider in line with a VirtualMachine.
package virtualmachine

import (
	"time"

	corev1 "k8s.io/api/core/v1"

	"github.com/capstan-operator/capstan"

	v1 "virtual-machine-operator/api/v1"
	"virtual-machine-operator/provider"
	"virtual-machine-operator/services"
)

const (
	poll = 2 * time.Second

	ReasonProviderFailed  = "ProviderFailed"
	ReasonMachineStarting = "MachineStarting"
	ReasonRunning         = "Running"
	ReasonDeleteFailed    = "DeleteFailed"
)

// Reconcile creates the machine at the provider, once per VirtualMachine, and follows its phase.
func Reconcile(r *operator.Request, vm *v1.VirtualMachine) *operator.Result {
	api, err := providerFor(r, vm)
	if err != nil {
		return operator.Fail(err)
	}

	machine, err := api.FindOrCreate(r, string(vm.UID), provider.Machine{Image: vm.Spec.Image, CPU: vm.Spec.CPU, Memory: vm.Spec.Memory})
	if err != nil {
		return operator.NotReady(ReasonProviderFailed, err)
	}

	vm.Status.ID = machine.ID
	vm.Status.Phase = string(machine.Phase)

	result := operator.Apply(connectionSecret(vm))
	if !machine.IsRunning() {
		return result.NotReadyf(ReasonMachineStarting, "the machine is %s", machine.Phase).RequeueAfter(poll)
	}

	return result.Ready(ReasonRunning, "the machine is running")
}

// Finalize deletes the machine at the provider before the VirtualMachine goes away.
func Finalize(r *operator.Request, vm *v1.VirtualMachine) *operator.Result {
	if vm.Status.ID == "" {
		return operator.Release()
	}

	api, err := providerFor(r, vm)
	if err != nil {
		return operator.Fail(err)
	}
	if err := api.Delete(r, vm.Status.ID); err != nil {
		return operator.NotReady(ReasonDeleteFailed, err)
	}

	return operator.Release()
}

func providerFor(r *operator.Request, vm *v1.VirtualMachine) (*provider.Client, error) {
	cfg, err := r.Require[v1.ProviderConfig](vm.Spec.ProviderRef)
	if err != nil {
		return nil, err
	}

	token, err := r.Require[corev1.Secret](cfg.Spec.SecretRef)
	if err != nil {
		return nil, err
	}

	return services.From(r).Provider(cfg.Spec.Endpoint, string(token.Data[v1.TokenKey])), nil
}

func connectionSecret(vm *v1.VirtualMachine) *corev1.Secret {
	return &corev1.Secret{
		Name:       vm.Name + "-connection",
		StringData: map[string]string{"id": vm.Status.ID},
	}
}
