package postgres

import (
	"fmt"
	"strings"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/capstan-operator/capstan"

	v1 "postgres-operator/api/v1"
	"postgres-operator/services"
)

const dataPath = "/var/lib/postgresql/data"

var (
	cpuRequest    = resource.MustParse("100m")
	memoryRequest = resource.MustParse("256Mi")
	memoryLimit   = resource.MustParse("512Mi")
)

func statefulSet(r *operator.Request, pg *v1.Postgres) *appsv1.StatefulSet {
	return &appsv1.StatefulSet{
		Spec: appsv1.StatefulSetSpec{
			Replicas:    new(pg.Spec.Replicas),
			ServiceName: pg.Name,
			Selector:    &metav1.LabelSelector{MatchLabels: operator.Labels(pg)},
			Template: corev1.PodTemplateSpec{
				Labels: operator.Labels(pg),
				Spec:   corev1.PodSpec{Containers: []corev1.Container{container(r, pg)}},
			},
			VolumeClaimTemplates: claimTemplates(r, pg),
		},
	}
}

func claimTemplates(r *operator.Request, pg *v1.Postgres) []corev1.PersistentVolumeClaim {
	if existing := r.Owned[appsv1.StatefulSet](); existing != nil {
		return existing.DeepCopy().Spec.VolumeClaimTemplates
	}

	return []corev1.PersistentVolumeClaim{{
		Name: "data",
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources:   corev1.VolumeResourceRequirements{Requests: corev1.ResourceList{corev1.ResourceStorage: pg.Spec.Storage}},
		},
	}}
}

func container(r *operator.Request, pg *v1.Postgres) corev1.Container {
	return corev1.Container{
		Name:  "postgres",
		Image: image(r, pg),
		Ports: []corev1.ContainerPort{{Name: "postgres", ContainerPort: port}},
		Env: []corev1.EnvVar{
			{Name: "POSTGRES_DB", Value: pg.Spec.Database},
			{Name: "POSTGRES_PASSWORD", ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{Name: passwordSecretName(pg), Key: passwordKey},
			}},
			{Name: "PGDATA", Value: dataPath + "/pgdata"},
		},
		VolumeMounts: []corev1.VolumeMount{{Name: "data", MountPath: dataPath}},
		ReadinessProbe: &corev1.Probe{
			Exec:             &corev1.ExecAction{Command: []string{"pg_isready", "-U", "postgres"}},
			PeriodSeconds:    5,
			TimeoutSeconds:   3,
			FailureThreshold: 3,
		},
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{corev1.ResourceCPU: cpuRequest, corev1.ResourceMemory: memoryRequest},
			Limits:   corev1.ResourceList{corev1.ResourceMemory: memoryLimit},
		},
	}
}

func image(r *operator.Request, pg *v1.Postgres) string {
	if pg.Spec.Image != "" {
		return pg.Spec.Image
	}

	return registryImage(r, pg)
}

func registryImage(r *operator.Request, pg *v1.Postgres) string {
	name := fmt.Sprintf("postgres:%s", pg.Spec.Version)
	if registry := strings.TrimRight(services.From(r).Registry, "/"); registry != "" {
		return registry + "/" + name
	}

	return name
}
