package postgres_test

import (
	"maps"
	"slices"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "postgres-operator/api/v1"
	"postgres-operator/controllers/postgres"
	"postgres-operator/services"
	"postgres-operator/tests/factory"
)

func reconcile(t *testing.T, pg *v1.Postgres, opts ...operatortest.Option) *operatortest.Outcome {
	t.Helper()
	opts = append(opts, operatortest.WithServices(&services.Services{}))

	return operatortest.Reconcile(t, postgres.Reconcile, pg, opts...)
}

func TestItAppliesASecretAServiceAndAStatefulSetNamedAfterThePostgres(t *testing.T) {
	outcome := reconcile(t, factory.Postgres())

	outcome.Applied[corev1.Secret]("orders")
	outcome.Applied[corev1.Service]("orders")
	outcome.Applied[appsv1.StatefulSet]("orders")
	if got, want := len(outcome.Result.Applied()), 3; got != want {
		t.Errorf("len(Applied()) = %d, want %d", got, want)
	}
}

func TestTheServiceIsHeadlessOnPort5432(t *testing.T) {
	pg := factory.Postgres()
	svc := reconcile(t, pg).Applied[corev1.Service]("orders")

	if got, want := svc.Spec.ClusterIP, corev1.ClusterIPNone; got != want {
		t.Errorf("service ClusterIP = %q, want %q", got, want)
	}
	if len(svc.Spec.Ports) != 1 || svc.Spec.Ports[0].Port != 5432 {
		t.Errorf("service Ports = %v, want one port 5432", svc.Spec.Ports)
	}
	if got, want := svc.Spec.Selector, operator.Labels(pg); !maps.Equal(got, want) {
		t.Errorf("service Selector = %v, want %v", got, want)
	}
}

func TestTheStatefulSetRunsTheRequestedImageReplicasAndDatabase(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) {
		p.Spec.Version = "16"
		p.Spec.Replicas = 3
		p.Spec.Database = "shop"
	})

	sts := reconcile(t, pg).Applied[appsv1.StatefulSet]("orders")

	c := sts.Spec.Template.Spec.Containers[0]
	if got, want := *sts.Spec.Replicas, int32(3); got != want {
		t.Errorf("Replicas = %d, want %d", got, want)
	}
	if got, want := sts.Spec.ServiceName, "orders"; got != want {
		t.Errorf("ServiceName = %q, want %q", got, want)
	}
	if got, want := c.Image, "postgres:16"; got != want {
		t.Errorf("Image = %q, want %q", got, want)
	}
	env := map[string]string{}
	for _, e := range c.Env {
		env[e.Name] = e.Value
	}
	if got, want := env["POSTGRES_DB"], "shop"; got != want {
		t.Errorf("env POSTGRES_DB = %q, want %q", got, want)
	}
	if got, want := env["PGDATA"], "/var/lib/postgresql/data/pgdata"; got != want {
		t.Errorf("env PGDATA = %q, want %q", got, want)
	}
	if got, want := c.Ports[0].ContainerPort, int32(5432); got != want {
		t.Errorf("ContainerPort = %d, want %d", got, want)
	}
}

func TestThePasswordComesFromTheSecretOfTheSamePostgres(t *testing.T) {
	sts := reconcile(t, factory.Postgres()).Applied[appsv1.StatefulSet]("orders")

	for _, e := range sts.Spec.Template.Spec.Containers[0].Env {
		if e.Name != "POSTGRES_PASSWORD" {
			continue
		}
		ref := e.ValueFrom.SecretKeyRef
		if got, want := ref.Name, "orders"; got != want {
			t.Errorf("secret ref Name = %q, want %q", got, want)
		}
		if got, want := ref.Key, "password"; got != want {
			t.Errorf("secret ref Key = %q, want %q", got, want)
		}

		return
	}
	t.Fatal("no POSTGRES_PASSWORD in the environment")
}

func TestTheDataVolumeClaimHasTheRequestedStorage(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Storage = resource.MustParse("25Gi") })

	sts := reconcile(t, pg).Applied[appsv1.StatefulSet]("orders")

	claim := sts.Spec.VolumeClaimTemplates[0]
	size := claim.Spec.Resources.Requests[corev1.ResourceStorage]
	if got, want := claim.Name, "data"; got != want {
		t.Errorf("claim Name = %q, want %q", got, want)
	}
	if want := resource.MustParse("25Gi"); size.Cmp(want) != 0 {
		t.Errorf("claim storage = %q, want %q", size.String(), want.String())
	}
	mount := sts.Spec.Template.Spec.Containers[0].VolumeMounts[0]
	if got, want := mount.Name, "data"; got != want {
		t.Errorf("mount Name = %q, want %q", got, want)
	}
	if got, want := mount.MountPath, "/var/lib/postgresql/data"; got != want {
		t.Errorf("mount MountPath = %q, want %q", got, want)
	}
}

func TestTheContainerProbesWithPgIsReadyAndRequestsItsResources(t *testing.T) {
	sts := reconcile(t, factory.Postgres()).Applied[appsv1.StatefulSet]("orders")

	c := sts.Spec.Template.Spec.Containers[0]
	probe := c.ReadinessProbe
	if got, want := probe.Exec.Command, []string{"pg_isready", "-U", "postgres"}; !slices.Equal(got, want) {
		t.Errorf("probe Command = %v, want %v", got, want)
	}
	if got, want := probe.PeriodSeconds, int32(5); got != want {
		t.Errorf("probe PeriodSeconds = %d, want %d", got, want)
	}
	if got, want := probe.TimeoutSeconds, int32(3); got != want {
		t.Errorf("probe TimeoutSeconds = %d, want %d", got, want)
	}
	if got, want := probe.FailureThreshold, int32(3); got != want {
		t.Errorf("probe FailureThreshold = %d, want %d", got, want)
	}
	if got, want := c.Resources.Requests.Cpu().String(), "100m"; got != want {
		t.Errorf("cpu request = %q, want %q", got, want)
	}
	if got, want := c.Resources.Requests.Memory().String(), "256Mi"; got != want {
		t.Errorf("memory request = %q, want %q", got, want)
	}
	if got, want := c.Resources.Limits.Memory().String(), "512Mi"; got != want {
		t.Errorf("memory limit = %q, want %q", got, want)
	}
	if _, limited := c.Resources.Limits[corev1.ResourceCPU]; limited {
		t.Error("the container has a cpu limit, want none")
	}
}

func TestANewSecretHoldsA32CharacterPasswordThatDiffersEachTime(t *testing.T) {
	first := string(reconcile(t, factory.Postgres()).Applied[corev1.Secret]("orders").Data["password"])
	second := string(reconcile(t, factory.Postgres()).Applied[corev1.Secret]("orders").Data["password"])

	if got, want := len(first), 32; got != want {
		t.Errorf("len(password) = %d, want %d", got, want)
	}
	if first == second {
		t.Errorf("two new passwords are both %q, want different ones", first)
	}
}

func TestAnExistingSecretKeepsItsPassword(t *testing.T) {
	existing := &corev1.Secret{
		Name: "orders",
		Data: map[string][]byte{"password": []byte("kept-password")},
	}

	got := reconcile(t, factory.Postgres(), operatortest.WithOwned(existing)).Applied[corev1.Secret]("orders")

	if got, want := string(got.Data["password"]), "kept-password"; got != want {
		t.Errorf("password = %q, want %q", got, want)
	}
}

func TestARegistryPrefixesTheImageWithoutADoubleSlash(t *testing.T) {
	tests := []struct {
		name     string
		registry string
		want     string
	}{
		{"no registry", "", "postgres:17"},
		{"bare host", "registry.example.com", "registry.example.com/postgres:17"},
		{"trailing slash", "registry.example.com/", "registry.example.com/postgres:17"},
		{"host with path", "registry.example.com/db", "registry.example.com/db/postgres:17"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := operatortest.WithServices(&services.Services{Registry: tt.registry})

			sts := reconcile(t, factory.Postgres(), cfg).Applied[appsv1.StatefulSet]("orders")

			if got := sts.Spec.Template.Spec.Containers[0].Image; got != tt.want {
				t.Errorf("Image with registry %q = %q, want %q", tt.registry, got, tt.want)
			}
		})
	}
}

func TestAPausedPostgresAppliesNothingAndIsNotReadyPaused(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Paused = true })

	outcome := reconcile(t, pg)

	ready := outcome.Result.Readiness()
	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	if ready == nil {
		t.Fatal("Readiness() = nil, want a readiness")
	}
	if ready.Ready {
		t.Error("Readiness().Ready = true, want false")
	}
	if got, want := ready.Reason, "Paused"; got != want {
		t.Errorf("Readiness().Reason = %q, want %q", got, want)
	}
	if got, want := ready.Message, "changes are frozen"; got != want {
		t.Errorf("Readiness().Message = %q, want %q", got, want)
	}
}

func TestTheEndpointIsTheAddressOfTheHeadlessService(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Namespace = "db" })

	reconcile(t, pg)

	if got, want := pg.Status.Endpoint, "orders.db.svc.cluster.local:5432"; got != want {
		t.Errorf("Endpoint = %q, want %q", got, want)
	}
}

func claim(name, app, size string) *corev1.PersistentVolumeClaim {
	return &corev1.PersistentVolumeClaim{
		Name: name, Labels: operator.Labels(factory.Postgres(func(p *v1.Postgres) { p.Name = app })),
		Spec: corev1.PersistentVolumeClaimSpec{
			Resources: corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse(size)}},
		},
		Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound},
	}
}

func TestAnExistingStatefulSetKeepsItsClaimTemplatesWhenTheStorageGrows(t *testing.T) {
	existing := reconcile(t, factory.Postgres()).Applied[appsv1.StatefulSet]("orders")
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Storage = resource.MustParse("20Gi") })

	sts := reconcile(t, pg, operatortest.WithOwned(existing)).Applied[appsv1.StatefulSet]("orders")

	if got, want := len(sts.Spec.VolumeClaimTemplates), 1; got != want {
		t.Fatalf("len(VolumeClaimTemplates) = %d, want %d", got, want)
	}
	size := sts.Spec.VolumeClaimTemplates[0].Spec.Resources.Requests[corev1.ResourceStorage]
	if want := resource.MustParse("10Gi"); size.Cmp(want) != 0 {
		t.Errorf("claim template storage = %q, want %q", size.String(), want.String())
	}
}

func TestTheClaimsOfThePodsArePatchedWithOnlyTheNewSize(t *testing.T) {
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Storage = resource.MustParse("20Gi") })
	claims := operatortest.WithObjects(
		claim("data-orders-0", "orders", "10Gi"),
		claim("data-orders-1", "orders", "10Gi"),
		claim("data-other-0", "other", "10Gi"),
		claim("backup-orders-0", "orders", "10Gi"),
		claim("data-orders-archive", "orders", "10Gi"),
	)

	outcome := reconcile(t, pg, claims)

	if got, want := len(outcome.Result.Patched()), 2; got != want {
		t.Fatalf("len(Patched()) = %d, want %d", got, want)
	}
	for _, name := range []string{"data-orders-0", "data-orders-1"} {
		patched := outcome.Patched[corev1.PersistentVolumeClaim](name)
		size := patched.Spec.Resources.Requests[corev1.ResourceStorage]
		if want := resource.MustParse("20Gi"); size.Cmp(want) != 0 {
			t.Errorf("%s storage = %q, want %q", name, size.String(), want.String())
		}
		if got := len(patched.Spec.AccessModes); got != 0 {
			t.Errorf("len(%s AccessModes) = %d, want 0", name, got)
		}
		if got := len(patched.Labels); got != 0 {
			t.Errorf("len(%s Labels) = %d, want 0", name, got)
		}
	}
}

func TestAClaimThatAlreadyHasTheRequestedSizeIsNotPatched(t *testing.T) {
	claims := operatortest.WithObjects(claim("data-orders-0", "orders", "10Gi"))

	outcome := reconcile(t, factory.Postgres(), claims)

	if got := len(outcome.Result.Patched()); got != 0 {
		t.Errorf("len(Patched()) = %d, want 0", got)
	}
}

func TestAClaimBiggerThanTheRequestedSizeIsNotPatched(t *testing.T) {
	claims := operatortest.WithObjects(claim("data-orders-0", "orders", "30Gi"))

	outcome := reconcile(t, factory.Postgres(), claims)

	if got := len(outcome.Result.Patched()); got != 0 {
		t.Errorf("len(Patched()) = %d, want 0", got)
	}
}

func TestAClaimThatIsNotBoundYetIsNotPatched(t *testing.T) {
	pending := claim("data-orders-0", "orders", "10Gi")
	pending.Status.Phase = corev1.ClaimPending
	pg := factory.Postgres(func(p *v1.Postgres) { p.Spec.Storage = resource.MustParse("20Gi") })

	outcome := reconcile(t, pg, operatortest.WithObjects(pending))

	if got := len(outcome.Result.Patched()); got != 0 {
		t.Errorf("len(Patched()) = %d, want 0", got)
	}
}
