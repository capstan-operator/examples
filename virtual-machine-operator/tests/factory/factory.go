// Package factory builds valid resources for tests.
package factory

import (
	corev1 "k8s.io/api/core/v1"

	v1 "virtual-machine-operator/api/v1"
)

// ProviderConfig returns a valid ProviderConfig after applying the modifiers.
func ProviderConfig(modify ...func(*v1.ProviderConfig)) *v1.ProviderConfig {
	cfg := &v1.ProviderConfig{
		Name: "cloud",
		Spec: v1.ProviderConfigSpec{Endpoint: "https://provider.test", SecretRef: "cloud-token"},
	}
	for _, m := range modify {
		m(cfg)
	}

	return cfg
}

// TokenSecret returns the Secret that the ProviderConfig from ProviderConfig names.
func TokenSecret() *corev1.Secret {
	return &corev1.Secret{
		Name:       "cloud-token",
		StringData: map[string]string{v1.TokenKey: "root"},
	}
}

// VirtualMachine returns a valid VirtualMachine after applying the modifiers.
func VirtualMachine(modify ...func(*v1.VirtualMachine)) *v1.VirtualMachine {
	vm := &v1.VirtualMachine{
		Name: "web",
		Spec: v1.VirtualMachineSpec{Image: "debian-12", CPU: 2, Memory: "2Gi", ProviderRef: "cloud"},
	}
	for _, m := range modify {
		m(vm)
	}

	return vm
}
