// Package factory builds valid resources for tests.
package factory

import v1 "network-block-operator/api/v1"

// NetworkBlock returns a valid NetworkBlock after applying the modifiers.
func NetworkBlock(modify ...func(*v1.NetworkBlock)) *v1.NetworkBlock {
	block := &v1.NetworkBlock{
		Name: "no-cloudflare",
		Spec: v1.NetworkBlockSpec{
			Direction:  v1.Egress,
			Namespaces: map[string]string{"blocked": "yes"},
			Block:      []v1.Entry{{CIDR: "1.1.1.1/32"}},
		},
	}

	for _, m := range modify {
		m(block)
	}

	return block
}

// InGroup selects the namespaces labelled with the group.
func InGroup(group string) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Namespaces = map[string]string{"group": group} }
}

// InEveryNamespace selects every namespace.
func InEveryNamespace() func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Namespaces = nil }
}

// WithBlock replaces the entries to block.
func WithBlock(entries ...v1.Entry) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Block = entries }
}

// WithCIDRs blocks the given ranges.
func WithCIDRs(cidrs ...string) func(*v1.NetworkBlock) {
	entries := make([]v1.Entry, len(cidrs))
	for i, c := range cidrs {
		entries[i] = v1.Entry{CIDR: c}
	}

	return WithBlock(entries...)
}

// WithProvider blocks the ranges of a provider.
func WithProvider(provider string) func(*v1.NetworkBlock) {
	return WithBlock(v1.Entry{Provider: provider})
}

// WithDirection sets the blocked direction.
func WithDirection(direction v1.Direction) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Direction = direction }
}

// WithPods selects the pods with the labels.
func WithPods(labels map[string]string) func(*v1.NetworkBlock) {
	return func(b *v1.NetworkBlock) { b.Spec.Pods = labels }
}
