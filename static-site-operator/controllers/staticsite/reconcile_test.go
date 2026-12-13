package staticsite_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/util/intstr"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/operatortest"

	v1 "static-site-operator/api/v1"
	"static-site-operator/controllers/staticsite"
	"static-site-operator/resolver"
	"static-site-operator/services"
	"static-site-operator/tests/factory"
)

const (
	commit     = "0123456789abcdef0123456789abcdef01234567"
	nextCommit = "fedcba9876543210fedcba9876543210fedcba98"
)

func resolving(commits map[string]string) resolver.Fake { return resolver.Fake{Commits: commits} }

func reconcile(t *testing.T, site *v1.StaticSite, r resolver.Resolver, opts ...operatortest.Option) *operatortest.Outcome {
	t.Helper()
	opts = append([]operatortest.Option{operatortest.WithServices(&services.Services{Resolver: r})}, opts...)

	return operatortest.Reconcile(t, staticsite.Reconcile, site, opts...)
}

func deployed(t *testing.T, site *v1.StaticSite) *appsv1.Deployment {
	t.Helper()

	return reconcile(t, site, resolving(map[string]string{"main": commit})).Applied[appsv1.Deployment]("docs")
}

func env(c corev1.Container) map[string]string {
	out := map[string]string{}
	for _, e := range c.Env {
		out[e.Name] = e.Value
	}

	return out
}

func assertNotReady(t *testing.T, ready *operator.Readiness, reason, message string) {
	t.Helper()
	if ready == nil {
		t.Fatal("Readiness() = nil, want not ready")
	}
	if ready.Ready {
		t.Error("Readiness().Ready = true, want false")
	}
	if ready.Reason != reason {
		t.Errorf("Readiness().Reason = %q, want %q", ready.Reason, reason)
	}
	if ready.Message != message {
		t.Errorf("Readiness().Message = %q, want %q", ready.Message, message)
	}
}

func TestItAppliesADeploymentAServiceAndAnIngressNamedAfterTheSite(t *testing.T) {
	outcome := reconcile(t, factory.StaticSite(), resolving(map[string]string{"main": commit}))

	outcome.Applied[appsv1.Deployment]("docs")
	outcome.Applied[corev1.Service]("docs")
	outcome.Applied[networkingv1.Ingress]("docs")
	if got, want := len(outcome.Result.Applied()), 3; got != want {
		t.Errorf("len(Applied()) = %d, want %d", got, want)
	}
}

func TestTheStatusCarriesTheFirst12CharactersOfTheCommitAndTheURL(t *testing.T) {
	site := factory.StaticSite()

	reconcile(t, site, resolving(map[string]string{"main": commit}))

	if got, want := site.Status.Revision, "0123456789ab"; got != want {
		t.Errorf("Status.Revision = %q, want %q", got, want)
	}
	if got, want := site.Status.URL, "http://docs.example.com"; got != want {
		t.Errorf("Status.URL = %q, want %q", got, want)
	}
}

func TestThePodTemplateIsAnnotatedWithTheRevision(t *testing.T) {
	d := deployed(t, factory.StaticSite())

	if got := d.Spec.Template.Annotations["web.acme.io/revision"]; got != "0123456789ab" {
		t.Errorf("revision annotation = %q, want %q", got, "0123456789ab")
	}
}

func TestANewCommitChangesTheRevisionAnnotationSoThePodsRoll(t *testing.T) {
	site := factory.StaticSite()
	before := reconcile(t, site, resolving(map[string]string{"main": commit})).Applied[appsv1.Deployment]("docs")

	after := reconcile(t, site, resolving(map[string]string{"main": nextCommit})).Applied[appsv1.Deployment]("docs")

	if before.Spec.Template.Annotations["web.acme.io/revision"] == after.Spec.Template.Annotations["web.acme.io/revision"] {
		t.Error("the pod template did not change with the commit")
	}
	if got := env(after.Spec.Template.Spec.InitContainers[0])["COMMIT"]; got != nextCommit {
		t.Errorf("clone COMMIT = %q, want %q", got, nextCommit)
	}
}

func TestTheDeploymentRollsOutWithoutLosingAPodAndGivesUpAfterFiveMinutes(t *testing.T) {
	d := deployed(t, factory.StaticSite())

	roll := d.Spec.Strategy.RollingUpdate
	if got, want := d.Spec.Strategy.Type, appsv1.RollingUpdateDeploymentStrategyType; got != want {
		t.Errorf("Strategy.Type = %q, want %q", got, want)
	}
	if got := roll.MaxUnavailable.IntValue(); got != 0 {
		t.Errorf("MaxUnavailable = %d, want 0", got)
	}
	if got := roll.MaxSurge.IntValue(); got != 1 {
		t.Errorf("MaxSurge = %d, want 1", got)
	}
	if got, want := *d.Spec.ProgressDeadlineSeconds, int32(300); got != want {
		t.Errorf("ProgressDeadlineSeconds = %d, want %d", got, want)
	}
	if got, want := *d.Spec.Replicas, int32(2); got != want {
		t.Errorf("Replicas = %d, want %d", got, want)
	}
}

func TestTheCloneInitContainerFetchesTheResolvedCommitOfTheRepository(t *testing.T) {
	d := deployed(t, factory.StaticSite())

	clone := d.Spec.Template.Spec.InitContainers[0]
	vars := env(clone)
	if got, want := clone.Name, "clone"; got != want {
		t.Errorf("clone Name = %q, want %q", got, want)
	}
	if got, want := clone.Image, "alpine/git"; got != want {
		t.Errorf("clone Image = %q, want %q", got, want)
	}
	if got, want := vars["REPOSITORY"], "https://example.com/acme/docs.git"; got != want {
		t.Errorf("clone REPOSITORY = %q, want %q", got, want)
	}
	if got := vars["COMMIT"]; got != commit {
		t.Errorf("clone COMMIT = %q, want %q", got, commit)
	}
	if script, want := clone.Command[2], `git fetch -q --depth 1 "$REPOSITORY" "$COMMIT"`; !strings.Contains(script, want) {
		t.Errorf("clone script = %q, want it to contain %q", script, want)
	}
}

func TestTheBuildInitContainerRunsTheCommandsThenCopiesTheOutput(t *testing.T) {
	d := deployed(t, factory.StaticSite(func(s *v1.StaticSite) {
		s.Spec.Build = v1.Build{Image: "node:20", Commands: []string{"pnpm i", "pnpm build"}, Output: "out"}
	}))

	build := d.Spec.Template.Spec.InitContainers[1]
	want := "set -e\npnpm i\npnpm build\ncp -R 'out'/. /site/"
	if got, want := build.Name, "build"; got != want {
		t.Errorf("build Name = %q, want %q", got, want)
	}
	if got, want := build.Image, "node:20"; got != want {
		t.Errorf("build Image = %q, want %q", got, want)
	}
	if got, want := build.WorkingDir, "/src"; got != want {
		t.Errorf("build WorkingDir = %q, want %q", got, want)
	}
	if got := build.Command[2]; got != want {
		t.Errorf("build script = %q, want %q", got, want)
	}
}

func TestNoCommandsStillCopiesTheOutput(t *testing.T) {
	d := deployed(t, factory.StaticSite(func(s *v1.StaticSite) {
		s.Spec.Build = v1.Build{Image: "alpine:3", Output: "."}
	}))

	if got, want := d.Spec.Template.Spec.InitContainers[1].Command[2], "set -e\ncp -R '.'/. /site/"; got != want {
		t.Errorf("build script = %q, want %q", got, want)
	}
}

func TestTheOutputFolderIsQuotedSoItCannotInjectACommand(t *testing.T) {
	d := deployed(t, factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Build.Output = "a'; rm -rf /; '" }))

	if got, want := d.Spec.Template.Spec.InitContainers[1].Command[2], `cp -R 'a'\''; rm -rf /; '\'''/. /site/`; !strings.HasSuffix(got, want) {
		t.Errorf("build script = %q, want suffix %q", got, want)
	}
}

func TestNginxServesTheBuiltFolderOnPort8080AndReportsReadyOnTheHomePage(t *testing.T) {
	d := deployed(t, factory.StaticSite())

	c := d.Spec.Template.Spec.Containers[0]
	if got, want := c.Image, "nginxinc/nginx-unprivileged:alpine"; got != want {
		t.Errorf("nginx Image = %q, want %q", got, want)
	}
	if got, want := c.Ports[0].ContainerPort, int32(8080); got != want {
		t.Errorf("nginx ContainerPort = %d, want %d", got, want)
	}
	mount := c.VolumeMounts[0]
	if got, want := mount.Name, "site"; got != want {
		t.Errorf("mount Name = %q, want %q", got, want)
	}
	if got, want := mount.MountPath, "/usr/share/nginx/html"; got != want {
		t.Errorf("mount MountPath = %q, want %q", got, want)
	}
	if !mount.ReadOnly {
		t.Error("mount ReadOnly = false, want true")
	}
	get := c.ReadinessProbe.HTTPGet
	if got, want := get.Path, "/"; got != want {
		t.Errorf("probe Path = %q, want %q", got, want)
	}
	if got, want := get.Port, intstr.FromInt32(8080); got != want {
		t.Errorf("probe Port = %v, want %v", got, want)
	}
}

func TestTheServiceMapsPort80ToTheNginxPort(t *testing.T) {
	svc := reconcile(t, factory.StaticSite(), resolving(map[string]string{"main": commit})).Applied[corev1.Service]("docs")

	port := svc.Spec.Ports[0]
	if got, want := port.Port, int32(80); got != want {
		t.Errorf("service Port = %d, want %d", got, want)
	}
	if got, want := port.TargetPort, intstr.FromInt32(8080); got != want {
		t.Errorf("service TargetPort = %v, want %v", got, want)
	}
	if got, want := svc.Spec.Selector["app"], "docs"; got != want {
		t.Errorf("service Selector[app] = %q, want %q", got, want)
	}
}

func TestTheIngressSendsTheHostToTheService(t *testing.T) {
	ing := reconcile(t, factory.StaticSite(), resolving(map[string]string{"main": commit})).Applied[networkingv1.Ingress]("docs")

	rule := ing.Spec.Rules[0]
	backend := rule.HTTP.Paths[0].Backend.Service
	if got, want := rule.Host, "docs.example.com"; got != want {
		t.Errorf("ingress Host = %q, want %q", got, want)
	}
	if got, want := backend.Name, "docs"; got != want {
		t.Errorf("ingress backend Name = %q, want %q", got, want)
	}
	if got, want := backend.Port.Number, int32(80); got != want {
		t.Errorf("ingress backend Port = %d, want %d", got, want)
	}
}

func TestItAsksToBeRunAgainAfterThePollInterval(t *testing.T) {
	site := factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "90s" })

	got := reconcile(t, site, resolving(map[string]string{"main": commit})).RequeueAfter()

	if want := 90 * time.Second; got != want {
		t.Errorf("RequeueAfter() = %s, want %s", got, want)
	}
}

func TestAnEmptyPollTurnsPollingOff(t *testing.T) {
	site := factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "" })

	got := reconcile(t, site, resolving(map[string]string{"main": commit})).RequeueAfter()

	if got != 0 {
		t.Errorf("RequeueAfter() = %s, want 0", got)
	}
}

func TestAFullCommitIsNeverPolled(t *testing.T) {
	site := factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Ref = commit })

	got := reconcile(t, site, resolver.Git{}).RequeueAfter()

	if got != 0 {
		t.Errorf("RequeueAfter() = %s, want 0", got)
	}
}

func TestAnUnresolvedRefWithNothingServedAppliesNothingAndIsNotReadyRefUnresolved(t *testing.T) {
	site := factory.StaticSite()

	outcome := reconcile(t, site, resolver.Fake{Err: errors.New("repository not found")})

	ready := outcome.Result.Readiness()
	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	assertNotReady(t, ready, "RefUnresolved", "repository not found")
	if got := site.Status.Revision; got != "" {
		t.Errorf("Status.Revision = %q, want empty", got)
	}
}

func TestAnUnresolvedRefWithNothingServedIsPolledAgain(t *testing.T) {
	got := reconcile(t, factory.StaticSite(), resolver.Fake{Err: errors.New("down")}).RequeueAfter()

	if want := 2 * time.Minute; got != want {
		t.Errorf("RequeueAfter() = %s, want %s", got, want)
	}
}

func TestAnUnresolvedRefKeepsApplyingTheCommitAlreadyServedAndIsNotReadyRefUnresolved(t *testing.T) {
	site := factory.StaticSite()
	served := deployed(t, site)

	outcome := reconcile(t, site, resolver.Fake{Err: errors.New("repository not found")}, operatortest.WithOwned(served))

	d := outcome.Applied[appsv1.Deployment]("docs")
	if got := env(d.Spec.Template.Spec.InitContainers[0])["COMMIT"]; got != commit {
		t.Errorf("clone COMMIT = %q, want the served %q", got, commit)
	}
	if got, want := len(outcome.Result.Applied()), 3; got != want {
		t.Errorf("len(Applied()) = %d, want %d", got, want)
	}
	assertNotReady(t, outcome.Result.Readiness(), "RefUnresolved", "serving 0123456789ab: repository not found")
	if got, want := site.Status.Revision, "0123456789ab"; got != want {
		t.Errorf("Status.Revision = %q, want %q", got, want)
	}
}

func TestAMissingRefKeepsTheCommitAlreadyServed(t *testing.T) {
	site := factory.StaticSite()
	served := deployed(t, site)
	site.Spec.Ref = "gone"

	outcome := reconcile(t, site, resolving(map[string]string{}), operatortest.WithOwned(served))

	d := outcome.Applied[appsv1.Deployment]("docs")
	if got := env(d.Spec.Template.Spec.InitContainers[0])["COMMIT"]; got != commit {
		t.Errorf("clone COMMIT = %q, want %q", got, commit)
	}
	assertNotReady(t, outcome.Result.Readiness(), "RefUnresolved", `serving 0123456789ab: ref "gone": no such ref`)
}

func TestAnUnresolvedRefWithACommitServedIsPolledAgain(t *testing.T) {
	site := factory.StaticSite()
	served := deployed(t, site)

	got := reconcile(t, site, resolver.Fake{Err: errors.New("down")}, operatortest.WithOwned(served)).RequeueAfter()

	if want := 2 * time.Minute; got != want {
		t.Errorf("RequeueAfter() = %s, want %s", got, want)
	}
}

func TestAnotherRepositoryDoesNotKeepTheCommitServedFromTheFirstOne(t *testing.T) {
	site := factory.StaticSite()
	served := deployed(t, site)
	site.Spec.Repository = "https://example.com/acme/other.git"

	outcome := reconcile(t, site, resolver.Fake{Err: errors.New("down")}, operatortest.WithOwned(served))

	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	assertNotReady(t, outcome.Result.Readiness(), "RefUnresolved", "down")
}

func TestARefThatResolvesToNoCommitIsAnUnresolvedRefAndNotAMessageWithANilError(t *testing.T) {
	outcome := reconcile(t, factory.StaticSite(), resolving(map[string]string{"main": ""}))

	if got := len(outcome.Result.Applied()); got != 0 {
		t.Errorf("len(Applied()) = %d, want 0", got)
	}
	assertNotReady(t, outcome.Result.Readiness(), "RefUnresolved", `ref "main" resolved to no commit`)
}
