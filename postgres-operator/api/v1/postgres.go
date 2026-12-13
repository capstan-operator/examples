package v1

import (
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// Postgres is a PostgreSQL server managed by the operator.
type Postgres struct {
	operator.Resource

	Spec   PostgresSpec   `json:"spec"`
	Status PostgresStatus `json:"status"`
}

func (p *Postgres) DeepCopyObject() runtime.Object { return operator.Copy(p) }

// PostgresSpec is the desired state of a Postgres.
type PostgresSpec struct {
	// Version is the PostgreSQL major version. It cannot change.
	Version string `json:"version,omitempty"`
	// Storage is the size of the data volume. It may grow, never shrink.
	Storage resource.Quantity `json:"storage,omitzero"`
	// Replicas is the number of PostgreSQL pods.
	Replicas int32 `json:"replicas,omitempty"`
	// Database is the name of the database created at first start.
	Database string `json:"database,omitempty"`
	// Image is the container image. When empty, the operator writes the image of the registry it runs with.
	Image string `json:"image,omitempty"`
	// PasswordSecret names a Secret in the same namespace that holds the password under the key password. When empty, the operator makes one.
	PasswordSecret string `json:"passwordSecret,omitempty"`
	// Paused freezes the server: nothing is applied while it is true.
	Paused bool `json:"paused,omitempty"`
}

// PostgresStatus is the observed state of a Postgres.
type PostgresStatus struct {
	operator.Status
	// Endpoint is the address that clients connect to.
	Endpoint string `json:"endpoint,omitempty"`
}

func (s *PostgresSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Version, schema.In("16", "17"), schema.Default("17"), schema.Immutable()),
		schema.Field(&s.Storage, schema.Default("10Gi")),
		schema.Field(&s.Replicas, schema.Min(1), schema.Max(3), schema.Default(1)),
		schema.Field(&s.Database, schema.Pattern(`^[a-z][a-z0-9_]*$`), schema.Default("app")),
		schema.CEL("quantity(string(self.storage)).compareTo(quantity(string(oldSelf.storage))) >= 0", "storage cannot shrink"),
	)
}

func (*Postgres) ShortNames() []string { return []string{"pg"} }

func (*Postgres) Columns() []operator.Column {
	return []operator.Column{{Name: "Endpoint", JSONPath: ".status.endpoint"}}
}

func init() {
	operator.Register(GroupVersion, &Postgres{})
}
