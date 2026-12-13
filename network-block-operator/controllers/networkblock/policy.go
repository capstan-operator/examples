package networkblock

import (
	"net/netip"
	"slices"

	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	v1 "network-block-operator/api/v1"
)

var everything = netip.MustParsePrefix("0.0.0.0/0")

func policy(block *v1.NetworkBlock, namespace string, blocked []netip.Prefix) *networkingv1.NetworkPolicy {
	peers := []networkingv1.NetworkPolicyPeer{{NamespaceSelector: &metav1.LabelSelector{}}}
	if !slices.Contains(blocked, everything) {
		peers = append(peers, networkingv1.NetworkPolicyPeer{IPBlock: &networkingv1.IPBlock{CIDR: everything.String(), Except: cidrs(blocked)}})
	}

	spec := networkingv1.NetworkPolicySpec{PodSelector: metav1.LabelSelector{MatchLabels: block.Spec.Pods}}
	if block.Spec.Direction != "egress" {
		spec.PolicyTypes = append(spec.PolicyTypes, networkingv1.PolicyTypeIngress)
		spec.Ingress = []networkingv1.NetworkPolicyIngressRule{{From: peers}}
	}
	if block.Spec.Direction == "egress" || block.Spec.Direction == "both" {
		spec.PolicyTypes = append(spec.PolicyTypes, networkingv1.PolicyTypeEgress)
		spec.Egress = []networkingv1.NetworkPolicyEgressRule{{To: peers}}
	}

	return &networkingv1.NetworkPolicy{Name: block.Name, Namespace: namespace, Spec: spec}
}

func cidrs(prefixes []netip.Prefix) []string {
	out := make([]string, len(prefixes))
	for i, p := range prefixes {
		out[i] = p.String()
	}

	return out
}
