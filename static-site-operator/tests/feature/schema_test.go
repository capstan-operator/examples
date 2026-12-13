package feature_test

import (
	"slices"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan/operatortest"

	v1 "static-site-operator/api/v1"
	"static-site-operator/tests"
	"static-site-operator/tests/factory"
)

func createRaw(t *testing.T, cluster *operatortest.Cluster, name string, spec map[string]any) error {
	t.Helper()
	c, err := client.New(cluster.RESTConfig(), client.Options{})
	if err != nil {
		t.Fatalf("client.New() = %v", err)
	}
	site := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "web.acme.io/v1",
		"kind":       "StaticSite",
		"metadata":   map[string]any{"name": name, "namespace": cluster.Namespace()},
		"spec":       spec,
	}}

	return c.Create(t.Context(), site)
}

func TestASpecWithOnlyTheRepositoryAndTheHostGetsTheDefaults(t *testing.T) {
	cluster := tests.New(t)
	if err := createRaw(t, cluster, "bare", map[string]any{"repository": "https://example.com/a.git", "host": "bare.example.com"}); err != nil {
		t.Fatalf("createRaw() = %v", err)
	}

	spec := cluster.Get[v1.StaticSite]("bare").Spec

	if got, want := spec.Ref, "main"; got != want {
		t.Errorf("default Ref = %q, want %q", got, want)
	}
	if got, want := spec.Replicas, int32(2); got != want {
		t.Errorf("default Replicas = %d, want %d", got, want)
	}
	if got, want := spec.Poll, "2m"; got != want {
		t.Errorf("default Poll = %q, want %q", got, want)
	}
	b := spec.Build
	if got, want := b.Image, "node:22-alpine"; got != want {
		t.Errorf("default Build.Image = %q, want %q", got, want)
	}
	if got, want := b.Commands, []string{"npm ci", "npm run build"}; !slices.Equal(got, want) {
		t.Errorf("default Build.Commands = %q, want %q", got, want)
	}
	if got, want := b.Output, "dist"; got != want {
		t.Errorf("default Build.Output = %q, want %q", got, want)
	}
}

func TestEmptyBuildCommandsAreKeptAndNotReplacedByTheDefault(t *testing.T) {
	cluster := tests.New(t)
	err := createRaw(t, cluster, "plain", map[string]any{
		"repository": "https://example.com/a.git",
		"host":       "plain.example.com",
		"build":      map[string]any{"image": "alpine:3", "commands": []any{}, "output": "."},
	})
	if err != nil {
		t.Fatalf("createRaw() = %v", err)
	}

	commands := cluster.Get[v1.StaticSite]("plain").Spec.Build.Commands

	if len(commands) != 0 {
		t.Errorf("Build.Commands = %q, want none", commands)
	}
}

func TestAPollBelow30SecondsIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "10s" }), "poll must be at least 30s")
}

func TestAPollOf30SecondsOrMoreIsAccepted(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "1h30m" }))
}

func TestAPollThatIsNotADurationIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "often" }), "poll")
}

func TestAnEmptyPollIsAccepted(t *testing.T) {
	cluster := tests.New(t)

	cluster.Create(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Poll = "" }))

	if got := cluster.Get[v1.StaticSite]("docs").Spec.Poll; got != "" {
		t.Errorf("Poll = %q, want empty", got)
	}
}

func TestARepositoryThatIsNotHTTPSIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Repository = "git@example.com:a/b.git" }), "repository")
}

func TestAHostThatIsNotADNSNameIsRejected(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Host = "Docs_Example" }), "host")
}

func TestElevenReplicasAreRejectedAndZeroToo(t *testing.T) {
	cluster := tests.New(t)

	cluster.AssertCreateRejected(factory.StaticSite(func(s *v1.StaticSite) { s.Spec.Replicas = 11 }), "replicas")
	if err := createRaw(t, cluster, "zero", map[string]any{"repository": "https://example.com/a.git", "host": "zero.example.com", "replicas": int64(0)}); err == nil {
		t.Error("createRaw() with 0 replicas = nil, want an error")
	}
}
