package v1alpha1

import (
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

const label = `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`

// Team is a group of people with a namespace of their own.
type Team struct {
	operator.Resource

	Spec   TeamSpec   `json:"spec"`
	Status TeamStatus `json:"status"`
}

func (t *Team) DeepCopyObject() runtime.Object { return operator.Copy(t) }

// TeamSpec is the desired state of a Team.
type TeamSpec struct {
	// Members are the users who may edit the objects of the team namespace.
	Members []string `json:"members"`
	// Quota limits what the team namespace may use.
	Quota Quota `json:"quota,omitzero"`
	// AllowFrom lists the teams whose namespaces may reach the team namespace.
	AllowFrom []string `json:"allowFrom,omitempty"`
}

// Quota is the compute limit of a team namespace.
type Quota struct {
	// CPU is the total CPU limit of the namespace.
	CPU resource.Quantity `json:"cpu,omitzero"`
	// Memory is the total memory limit of the namespace.
	Memory resource.Quantity `json:"memory,omitzero"`
}

// TeamStatus is the observed state of a Team.
type TeamStatus struct {
	operator.Status
	// Namespace is the namespace of the team.
	Namespace string `json:"namespace,omitempty"`
}

func (t *Team) Rules() schema.Rules {
	return schema.For(t,
		schema.CEL(`self.metadata.name.size() <= 57 && self.metadata.name.matches('`+label+`')`, "The name must be a DNS label of at most 57 characters."),
	)
}

func (s *TeamSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Members, schema.Required(), schema.Min(1), schema.Max(100)),
		schema.Field(&s.AllowFrom, schema.Max(50)),
	)
}

func (s *TeamSpec) Schema(props *apiextensionsv1.JSONSchemaProps) {
	member := props.Properties["members"].Items.Schema
	member.MinLength, member.MaxLength = ptr.To[int64](1), ptr.To[int64](253)

	team := props.Properties["allowFrom"].Items.Schema
	team.Pattern, team.MaxLength = label, ptr.To[int64](57)
}

func (q *Quota) Rules() schema.Rules {
	return schema.For(q,
		schema.Field(&q.CPU, schema.Default("4")),
		schema.Field(&q.Memory, schema.Default("8Gi")),
	)
}

func (*Team) Scope() operator.Scope { return operator.ClusterScoped }

func (*Team) Columns() []operator.Column {
	return []operator.Column{{Name: "Namespace", JSONPath: ".status.namespace"}}
}

func init() {
	operator.Register(GroupVersion, &Team{})
}
