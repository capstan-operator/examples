package feature_test

import (
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "static-site-operator/api/v1"
	"static-site-operator/tests"
	"static-site-operator/tests/factory"
)

const nextCommit = "fedcba9876543210fedcba9876543210fedcba98"

func TestAStaticSiteCreatesItsDeploymentServiceAndIngressOwnedByIt(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.StaticSite())

	site := cluster.Get[v1.StaticSite]("docs")
	for name, owned := range map[string]metav1.Object{
		"Deployment": cluster.Get[appsv1.Deployment]("docs"),
		"Service":    cluster.Get[corev1.Service]("docs"),
		"Ingress":    cluster.Get[networkingv1.Ingress]("docs"),
	} {
		if !metav1.IsControlledBy(owned, site) {
			t.Errorf("%s is not controlled by the StaticSite, owners = %v", name, owned.GetOwnerReferences())
		}
	}
}

func TestTheStatusTellsTheRevisionAndTheURL(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.StaticSite())

	cluster.AssertThat[v1.StaticSite]("docs", "the revision and the url", func(s *v1.StaticSite) bool {
		return s.Status.Revision == "0123456789ab" && s.Status.URL == "http://docs.example.com"
	})
}

func TestANewCommitOnTheRefRollsTheDeploymentToTheNewRevision(t *testing.T) {
	refs := tests.NewRefs()
	cluster := tests.NewResolving(t, refs)
	cluster.Create(factory.StaticSite())
	cluster.AssertThat[appsv1.Deployment]("docs", "the first revision", func(d *appsv1.Deployment) bool {
		return d.Spec.Template.Annotations["web.acme.io/revision"] == "0123456789ab"
	})

	refs.Set("main", nextCommit)
	cluster.Update[v1.StaticSite]("docs", func(s *v1.StaticSite) { s.Spec.Replicas = 3 })

	cluster.AssertThat[appsv1.Deployment]("docs", "the new revision", func(d *appsv1.Deployment) bool {
		return d.Spec.Template.Annotations["web.acme.io/revision"] == "fedcba987654" && *d.Spec.Replicas == 3
	})
}

func TestARefThatCannotBeResolvedIsNotReadyRefUnresolved(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Ref = "nope" }))

	cluster.AssertCondition[v1.StaticSite]("docs", "Ready", metav1.ConditionFalse, "RefUnresolved")
	if got := cluster.Get[v1.StaticSite]("docs").Status.Revision; got != "" {
		t.Errorf("Status.Revision = %q, want empty", got)
	}
}

func TestARefThatDisappearsKeepsServingTheCommitAndIsNotReadyRefUnresolved(t *testing.T) {
	cluster := tests.New(t)
	cluster.Create(factory.StaticSite())
	cluster.AssertThat[appsv1.Deployment]("docs", "the first revision", func(d *appsv1.Deployment) bool {
		return d.Spec.Template.Annotations["web.acme.io/revision"] == "0123456789ab"
	})

	cluster.Update[v1.StaticSite]("docs", func(s *v1.StaticSite) {
		s.Spec.Ref = "nope"
		s.Spec.Replicas = 3
	})

	cluster.AssertCondition[v1.StaticSite]("docs", "Ready", metav1.ConditionFalse, "RefUnresolved")
	cluster.AssertThat[appsv1.Deployment]("docs", "3 replicas on the served revision", func(d *appsv1.Deployment) bool {
		return *d.Spec.Replicas == 3 && d.Spec.Template.Annotations["web.acme.io/revision"] == "0123456789ab"
	})
	if got := cluster.Get[v1.StaticSite]("docs").Status.Revision; got != "0123456789ab" {
		t.Errorf("Status.Revision = %q, want %q", got, "0123456789ab")
	}
}
