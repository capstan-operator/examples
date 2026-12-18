// Package networkblock turns a NetworkBlock into NetworkPolicies.
package networkblock

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/capstan-operator/capstan"

	v1 "network-block-operator/api/v1"
	"network-block-operator/services"
)

const (
	// MaxRanges is the most ranges a block may hold after merging.
	MaxRanges    = 2000
	refreshEvery = 6 * time.Hour
	retryAfter   = 5 * time.Minute

	ReasonProviderUnavailable  = "ProviderUnavailable"
	ReasonTooManyRanges        = "TooManyRanges"
	ReasonNamespacesUnreadable = "NamespacesUnreadable"
)

// Reconcile applies one NetworkPolicy to every namespace the block selects, and prunes the ones of namespaces it no longer selects.
func Reconcile(r *operator.Request, block *v1.NetworkBlock) *operator.Result {
	prefixes, err := ranges(r, services.From(r).Catalog, block.Spec.Block)
	if err != nil {
		return operator.NotReady(ReasonProviderUnavailable, err).RequeueAfter(retryAfter)
	}
	if len(prefixes) > MaxRanges {
		return operator.NotReadyf(
			ReasonTooManyRanges,
			"%d ranges after merging, the limit is %d",
			len(prefixes),
			MaxRanges,
		).RequeueAfter(refreshEvery)
	}

	namespaces, err := r.List[corev1.Namespace](block.Spec.Namespaces)
	if err != nil {
		return operator.NotReady(ReasonNamespacesUnreadable, err).RequeueAfter(retryAfter)
	}

	var policies []client.Object
	for _, ns := range namespaces {
		if ns.DeletionTimestamp.IsZero() {
			policies = append(policies, policy(block, ns.Name, prefixes))
		}
	}

	block.Status.Ranges = int32(len(prefixes))
	block.Status.Policies = int32(len(policies))

	return operator.Apply(policies...).RequeueAfter(refreshEvery)
}
