package feature_test

import (
	"strings"
	"testing"

	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1 "postgres-operator/api/v1"
	"postgres-operator/tests"
	"postgres-operator/tests/factory"
)

func TestShrinkingTheStorageIsRejectedByTheAPIServer(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())

	cluster.AssertUpdateRejected[v1.Postgres]("orders", "storage cannot shrink", func(pg *v1.Postgres) {
		pg.Spec.Storage = resource.MustParse("5Gi")
	})
}

func TestGrowingTheStorageIsAccepted(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())

	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Storage = resource.MustParse("20Gi") })

	cluster.AssertThat[v1.Postgres]("orders", "20Gi of storage", func(pg *v1.Postgres) bool {
		return pg.Spec.Storage.Cmp(resource.MustParse("20Gi")) == 0
	})
}

func TestStorageInAnotherUnitIsComparedByValue(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())

	cluster.AssertUpdateRejected[v1.Postgres]("orders", "storage cannot shrink", func(pg *v1.Postgres) {
		pg.Spec.Storage = resource.MustParse("9000Mi")
	})
	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Storage = resource.MustParse("10240Mi") })
}

func TestChangingTheVersionIsRejectedByTheAPIServer(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())

	cluster.AssertUpdateRejected[v1.Postgres]("orders", "version is immutable", func(pg *v1.Postgres) { pg.Spec.Version = "16" })
}

func TestAVersionOutsideTheSupportedOnesIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.Version = "15" }), "version")
}

func TestFourReplicasAreRejectedByTheAPIServer(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.Replicas = 4 }), "replicas")
}

func TestADatabaseNameThatBreaksThePatternIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.Database = "1-orders" }), "database")
}

func TestAnEmptySpecGetsTheDefaults(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(&v1.Postgres{Name: "bare"})

	pg := cluster.Get[v1.Postgres]("bare")

	spec := pg.Spec
	if got, want := spec.Version, "17"; got != want {
		t.Errorf("default Version = %q, want %q", got, want)
	}
	if want := resource.MustParse("10Gi"); spec.Storage.Cmp(want) != 0 {
		t.Errorf("default Storage = %q, want %q", spec.Storage.String(), want.String())
	}
	if got, want := spec.Replicas, int32(1); got != want {
		t.Errorf("default Replicas = %d, want %d", got, want)
	}
	if got, want := spec.Database, "app"; got != want {
		t.Errorf("default Database = %q, want %q", got, want)
	}
	if spec.Paused {
		t.Error("default Paused = true, want false")
	}
}

func TestStorageWrittenAsAPlainNumberIsComparedByValue(t *testing.T) {
	cluster := tests.New(t)
	c, err := client.New(cluster.RESTConfig(), client.Options{})
	if err != nil {
		t.Fatalf("client.New() = %v", err)
	}
	pg := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "db.acme.io/v1",
		"kind":       "Postgres",
		"metadata":   map[string]any{"name": "plain", "namespace": cluster.Namespace()},
		"spec":       map[string]any{"storage": int64(10)},
	}}
	if err := c.Create(t.Context(), pg); err != nil {
		t.Fatalf("Create() = %v", err)
	}

	if err := unstructured.SetNestedField(pg.Object, int64(20), "spec", "storage"); err != nil {
		t.Fatalf("SetNestedField() = %v", err)
	}
	if err := c.Update(t.Context(), pg); err != nil {
		t.Fatalf("Update() growing a numeric storage = %v", err)
	}
	if err := unstructured.SetNestedField(pg.Object, int64(5), "spec", "storage"); err != nil {
		t.Fatalf("SetNestedField() = %v", err)
	}
	if err := c.Update(t.Context(), pg); err == nil || !strings.Contains(err.Error(), "storage cannot shrink") {
		t.Errorf("Update() shrinking a numeric storage = %v, want an error containing %q", err, "storage cannot shrink")
	}
}
