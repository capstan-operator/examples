// Package factory builds valid resources for tests.
package factory

import v1 "network-block-operator/api/v1"

// NetworkBlock returns a valid NetworkBlock after applying the modifiers.
func NetworkBlock(modify ...func(*v1.NetworkBlock)) *v1.NetworkBlock {
	block := &v1.NetworkBlock{
		Name: "no-cloudflare",
		Spec: v1.NetworkBlockSpec{
			Direction:  "egress",
			Namespaces: map[string]string{"blocked": "yes"},
			Block:      []v1.Entry{{CIDR: "1.1.1.1/32"}},
		},
	}

	for _, m := range modify {
		m(block)
	}

	return block
}
