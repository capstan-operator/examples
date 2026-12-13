// Package staticsite reconciles StaticSite objects into a Deployment, a Service and an Ingress.
package staticsite

import (
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"

	"github.com/capstan-operator/capstan"

	v1 "static-site-operator/api/v1"
	"static-site-operator/resolver"
	"static-site-operator/services"
)

const revisionLength = 12

// Reconcile applies the Deployment, the Service and the Ingress of a StaticSite.
func Reconcile(r *operator.Request, site *v1.StaticSite) *operator.Result {
	commit, unresolved := resolve(r, site)
	if unresolved != nil {
		commit = servedCommit(r.Owned[appsv1.Deployment](), site.Spec.Repository)
		if commit == "" {
			return operator.NotReady("RefUnresolved", "%s", unresolved).RequeueAfter(pollOf(site))
		}
	}

	site.Status.Revision = commit[:min(revisionLength, len(commit))]
	site.Status.URL = "http://" + site.Spec.Host

	result := operator.Apply(
		deployment(site, commit),
		service(site),
		ingress(site),
	).RequeueAfter(pollOf(site))
	if unresolved != nil {
		return result.NotReady("RefUnresolved", "serving %s: %s", site.Status.Revision, unresolved)
	}

	return result
}

func resolve(r *operator.Request, site *v1.StaticSite) (string, error) {
	commit, err := services.From(r).Resolver.Resolve(r, site.Spec.Repository, site.Spec.Ref)
	if err != nil {
		return "", err
	}
	if commit == "" {
		return "", fmt.Errorf("ref %q resolved to no commit", site.Spec.Ref)
	}

	return commit, nil
}

func pollOf(site *v1.StaticSite) time.Duration {
	if resolver.IsCommit(site.Spec.Ref) {
		return 0
	}
	poll, err := time.ParseDuration(site.Spec.Poll)
	if err != nil {
		return 0
	}

	return poll
}
