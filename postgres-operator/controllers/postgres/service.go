package postgres

import (
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/capstan-operator/capstan"
	v1 "postgres-operator/api/v1"
)

func service(pg *v1.Postgres) *corev1.Service {
	return &corev1.Service{
		Spec: corev1.ServiceSpec{
			ClusterIP: corev1.ClusterIPNone,
			Selector:  operator.Labels(pg),
			Ports:     []corev1.ServicePort{{Name: "postgres", Port: port, TargetPort: intstr.FromInt32(port)}},
		},
	}
}
