package feature_test

import (
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan"
	v1 "postgres-operator/api/v1"
	"postgres-operator/tests"
	"postgres-operator/tests/factory"
)

func TestAPostgresCreatesItsSecretServiceAndStatefulSetOwnedByIt(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Postgres())

	pg := cluster.Get[v1.Postgres]("orders")
	for name, owned := range map[string]metav1.Object{
		"Secret":      cluster.Get[corev1.Secret]("orders"),
		"Service":     cluster.Get[corev1.Service]("orders"),
		"StatefulSet": cluster.Get[appsv1.StatefulSet]("orders"),
	} {
		if !metav1.IsControlledBy(owned, pg) {
			t.Errorf("%s is not controlled by the Postgres, owners = %v", name, owned.GetOwnerReferences())
		}
	}
}

func TestThePasswordStaysTheSameWhenTheReplicasChange(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())
	before := string(cluster.Get[corev1.Secret]("orders").Data["password"])
	if got, want := len(before), 32; got != want {
		t.Fatalf("password length = %d, want %d", got, want)
	}

	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Replicas = 2 })

	cluster.AssertThat[appsv1.StatefulSet]("orders", "2 replicas", func(s *appsv1.StatefulSet) bool { return *s.Spec.Replicas == 2 })
	if after := string(cluster.Get[corev1.Secret]("orders").Data["password"]); after != before {
		t.Errorf("password after the update = %q, want the unchanged %q", after, before)
	}
}

func TestTheStatusTellsWhereToConnect(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Postgres())

	cluster.AssertThat[v1.Postgres]("orders", "the endpoint", func(pg *v1.Postgres) bool {
		return pg.Status.Endpoint == "orders."+cluster.Namespace()+".svc.cluster.local:5432"
	})
}

func TestAPausedPostgresCreatesNothingAndIsNotReadyPaused(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.Postgres(func(pg *v1.Postgres) { pg.Spec.Paused = true }))

	cluster.AssertCondition[v1.Postgres]("orders", "Ready", metav1.ConditionFalse, "Paused")
	if got := cluster.Get[v1.Postgres]("orders").Status.Endpoint; got != "" {
		t.Errorf("Endpoint = %q, want empty", got)
	}
}

func TestGrowingTheStorageGrowsTheClaimsAndTheStatefulSetKeepsApplying(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())
	cluster.AssertExists[appsv1.StatefulSet]("orders")
	cluster.Create(&storagev1.StorageClass{
		Name:                 "expandable",
		Provisioner:          "example.com/none",
		AllowVolumeExpansion: new(true),
	})
	cluster.Create(&corev1.PersistentVolumeClaim{
		Name: "data-orders-0", Labels: operator.Labels(factory.Postgres()),
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			StorageClassName: new("expandable"),
			Resources:        corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("10Gi")}},
		},
	})

	cluster.UpdateStatus[corev1.PersistentVolumeClaim]("data-orders-0", func(c *corev1.PersistentVolumeClaim) { c.Status.Phase = corev1.ClaimBound })

	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Storage = resource.MustParse("20Gi") })
	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Replicas = 2 })

	cluster.AssertThat[corev1.PersistentVolumeClaim]("data-orders-0", "20Gi requested and no owner", func(c *corev1.PersistentVolumeClaim) bool {
		size := c.Spec.Resources.Requests[corev1.ResourceStorage]
		return size.Cmp(resource.MustParse("20Gi")) == 0 && len(c.OwnerReferences) == 0
	})
	cluster.AssertThat[appsv1.StatefulSet]("orders", "2 replicas", func(s *appsv1.StatefulSet) bool { return *s.Spec.Replicas == 2 })
	cluster.AssertCondition[v1.Postgres]("orders", "Ready", metav1.ConditionFalse, "Progressing")
}

func TestAClaimThatIsBoundLaterIsGrownWithoutAnotherChange(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.Postgres())
	cluster.AssertExists[appsv1.StatefulSet]("orders")
	cluster.Create(&storagev1.StorageClass{
		Name:                 "expandable",
		Provisioner:          "example.com/none",
		AllowVolumeExpansion: new(true),
	})
	cluster.Create(&corev1.PersistentVolumeClaim{
		Name: "data-orders-0", Labels: operator.Labels(factory.Postgres()),
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			StorageClassName: new("expandable"),
			Resources:        corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: resource.MustParse("10Gi")}},
		},
	})
	cluster.Update[v1.Postgres]("orders", func(pg *v1.Postgres) { pg.Spec.Storage = resource.MustParse("20Gi") })
	cluster.AssertCondition[v1.Postgres]("orders", "Ready", metav1.ConditionFalse, "Progressing")

	time.Sleep(2 * time.Second)
	cluster.UpdateStatus[corev1.PersistentVolumeClaim]("data-orders-0", func(c *corev1.PersistentVolumeClaim) { c.Status.Phase = corev1.ClaimBound })

	cluster.AssertThat[corev1.PersistentVolumeClaim]("data-orders-0", "20Gi requested", func(c *corev1.PersistentVolumeClaim) bool {
		size := c.Spec.Resources.Requests[corev1.ResourceStorage]
		return size.Cmp(resource.MustParse("20Gi")) == 0
	})
}
