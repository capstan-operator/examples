package staticsite

import (
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"

	v1 "static-site-operator/api/v1"
)

func service(site *v1.StaticSite) *corev1.Service {
	return &corev1.Service{
		Name:      site.Name,
		Namespace: site.Namespace,
		Labels:    labels(site),
		Spec: corev1.ServiceSpec{
			Selector: labels(site),
			Ports:    []corev1.ServicePort{{Name: "http", Port: 80, TargetPort: intstr.FromInt32(servePort)}},
		},
	}
}

func ingress(site *v1.StaticSite) *networkingv1.Ingress {
	return &networkingv1.Ingress{
		Name:      site.Name,
		Namespace: site.Namespace,
		Labels:    labels(site),
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{{
				Host: site.Spec.Host,
				HTTP: &networkingv1.HTTPIngressRuleValue{
					Paths: []networkingv1.HTTPIngressPath{{
						Path:     "/",
						PathType: ptr.To(networkingv1.PathTypePrefix),
						Backend: networkingv1.IngressBackend{Service: &networkingv1.IngressServiceBackend{
							Name: site.Name,
							Port: networkingv1.ServiceBackendPort{Number: 80},
						}},
					}},
				},
			}},
		},
	}
}
