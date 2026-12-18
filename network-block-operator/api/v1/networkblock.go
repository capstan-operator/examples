package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

const ipv4CIDR = `^((25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])/(3[0-2]|[12]?[0-9])$`

// Direction is the traffic that a NetworkBlock blocks.
type Direction string

const (
	Ingress Direction = "ingress"
	Egress  Direction = "egress"
	Both    Direction = "both"
)

// BlocksIngress is true unless the block covers egress only.
func (d Direction) BlocksIngress() bool { return d != Egress }

// BlocksEgress is true for egress and both.
func (d Direction) BlocksEgress() bool { return d == Egress || d == Both }

// NetworkBlock blocks traffic from or to IP ranges in the selected namespaces.
type NetworkBlock struct {
	operator.Resource

	Spec   NetworkBlockSpec   `json:"spec"`
	Status NetworkBlockStatus `json:"status"`
}

func (b *NetworkBlock) DeepCopyObject() runtime.Object { return operator.Copy(b) }

// NetworkBlockSpec is the desired state of a NetworkBlock.
type NetworkBlockSpec struct {
	// Direction is the traffic that is blocked: ingress, egress or both.
	Direction Direction `json:"direction,omitempty"`
	// Namespaces are the labels of the namespaces that get the block. Empty selects every namespace.
	Namespaces map[string]string `json:"namespaces,omitempty"`
	// Pods are the labels of the pods that the block covers. Empty selects every pod.
	Pods map[string]string `json:"pods,omitempty"`
	// Block lists the ranges to block, from 1 to 50 entries.
	Block []Entry `json:"block"`
}

// Entry is one source of ranges: a provider or a CIDR.
type Entry struct {
	// Provider is a cloud provider that publishes its ranges.
	Provider string `json:"provider,omitempty"`
	// Regions limits the provider ranges to these regions.
	Regions []string `json:"regions,omitempty"`
	// Services limits the provider ranges to these services.
	Services []string `json:"services,omitempty"`
	// CIDR is an IPv4 range.
	CIDR string `json:"cidr,omitempty"`
}

// NetworkBlockStatus is the observed state of a NetworkBlock.
type NetworkBlockStatus struct {
	operator.Status
	// Ranges is the number of ranges left after merging.
	Ranges int32 `json:"ranges,omitempty"`
	// Policies is the number of NetworkPolicies the block owns.
	Policies int32 `json:"policies,omitempty"`
}

func (s *NetworkBlockSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Direction, schema.In(Ingress, Egress, Both), schema.Default(Ingress)),
		schema.Field(&s.Block, schema.Required(), schema.Min(1), schema.Max(50)),
		schema.Each(&s.Block, func(e *Entry) schema.Rules {
			return schema.For(e,
				schema.Field(&e.Provider, schema.In("aws", "google", "cloudflare")),
				schema.Field(&e.CIDR, schema.Pattern(ipv4CIDR)),
				schema.CEL("has(self.provider) != has(self.cidr)", "Set either provider or cidr."),
				schema.CEL("has(self.provider) || (!has(self.regions) && !has(self.services))", "Regions and services need a provider."),
			)
		}),
	)
}

func (*NetworkBlock) ShortNames() []string { return []string{"nb"} }

func (*NetworkBlock) Scope() operator.Scope { return operator.ClusterScoped }

func (*NetworkBlock) Columns() []operator.Column {
	return []operator.Column{
		operator.ReadyColumn(),
		{Name: "Direction", JSONPath: ".spec.direction"},
		{Name: "Ranges", Type: "integer", JSONPath: ".status.ranges"},
		{Name: "Policies", Type: "integer", JSONPath: ".status.policies"},
		operator.AgeColumn(),
	}
}
