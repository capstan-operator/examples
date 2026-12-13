package feature_test

import (
	"sync/atomic"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan/httpclienttest"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "virtual-machine-operator/api/v1"
	"virtual-machine-operator/tests"
	"virtual-machine-operator/tests/factory"
)

func booted(t *testing.T) (*operatortest.Cluster, *httpclienttest.Fake) {
	t.Helper()
	client, fake := operatortest.HTTP(t)

	return tests.New(t, operatortest.WithHTTP(client)), fake
}

func TestAMachineIsProvisioningUntilTheProviderSaysRunning(t *testing.T) {
	cluster, fake := booted(t)
	var running atomic.Bool
	fake.Respond("provider.test/vms", httpclienttest.AnswerFunc(func(*httpclienttest.Request) httpclienttest.Answer {
		if running.Load() {
			return httpclienttest.JSON(map[string]string{"id": "vm-1", "phase": "Running"})
		}
		return httpclienttest.JSON(map[string]string{"id": "vm-1", "phase": "Provisioning"})
	}))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.ProviderConfig())
	cluster.Create(factory.VirtualMachine())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionFalse, "Provisioning")
	running.Store(true)
	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionTrue, "Running")
	cluster.AssertThat[corev1.Secret]("web-connection", "holds the id", func(s *corev1.Secret) bool {
		return string(s.Data["id"]) == "vm-1"
	})
	cluster.AssertThat[v1.VirtualMachine]("web", "shows the id and the phase", func(vm *v1.VirtualMachine) bool {
		return vm.Status.ID == "vm-1" && vm.Status.Phase == "Running"
	})
}

func TestEveryCreateCarriesTheResourceUIDAsIdempotencyKey(t *testing.T) {
	cluster, fake := booted(t)
	fake.Respond("provider.test/vms", httpclienttest.JSON(map[string]string{"id": "vm-1", "phase": "Running"}))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.ProviderConfig())

	cluster.Create(factory.VirtualMachine())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionTrue, "Running")
	uid := string(cluster.Get[v1.VirtualMachine]("web").UID)
	fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "POST" && req.HasHeader("Idempotency-Key", uid) && req.HasHeader("Authorization", "Bearer root")
	})
}

func TestDeletingTheResourceDeletesTheMachine(t *testing.T) {
	cluster, fake := booted(t)
	fake.Respond("provider.test/vms/vm-1", httpclienttest.Status(204)).
		Respond("provider.test/vms", httpclienttest.JSON(map[string]string{"id": "vm-1", "phase": "Running"}))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.ProviderConfig())
	cluster.Create(factory.VirtualMachine())
	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionTrue, "Running")

	cluster.Delete[v1.VirtualMachine]("web")

	cluster.AssertMissing[v1.VirtualMachine]("web")
	fake.AssertSent(func(req *httpclienttest.Request) bool { return req.Method == "DELETE" })
}

func TestAMissingProviderConfigIsNotReady(t *testing.T) {
	cluster, _ := booted(t)

	cluster.Create(factory.VirtualMachine())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionFalse, "ProviderConfigMissing")
}

func TestAMissingTokenSecretIsNotReady(t *testing.T) {
	cluster, _ := booted(t)
	cluster.Create(factory.ProviderConfig())

	cluster.Create(factory.VirtualMachine())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionFalse, "SecretMissing")
}

func TestAProviderConfigCreatedLaterMakesTheMachineProgress(t *testing.T) {
	cluster, fake := booted(t)
	fake.Respond("provider.test/vms", httpclienttest.JSON(map[string]string{"id": "vm-1", "phase": "Running"}))
	cluster.Create(factory.VirtualMachine())
	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionFalse, "ProviderConfigMissing")

	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.ProviderConfig())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionTrue, "Running")
}

func TestAProviderErrorIsNotReadyAndCreatesNoSecret(t *testing.T) {
	cluster, fake := booted(t)
	fake.Respond("provider.test/vms", httpclienttest.Status(500))
	cluster.Create(factory.TokenSecret())
	cluster.Create(factory.ProviderConfig())

	cluster.Create(factory.VirtualMachine())

	cluster.AssertCondition[v1.VirtualMachine]("web", "Ready", metav1.ConditionFalse, "ProviderFailed")
	cluster.AssertMissing[corev1.Secret]("web-connection")
}
