package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// ExternalSecret copies values from an outside secret store into a Kubernetes Secret.
type ExternalSecret struct {
	operator.Resource
	Spec   ExternalSecretSpec   `json:"spec"`
	Status ExternalSecretStatus `json:"status"`
}

func (e *ExternalSecret) DeepCopyObject() runtime.Object { return operator.Copy(e) }

// ExternalSecretSpec is the desired state of an ExternalSecret.
type ExternalSecretSpec struct {
	// SecretStoreRef names the SecretStore to read from.
	SecretStoreRef string `json:"secretStoreRef"`
	// RefreshInterval is how often the values are read again. Zero reads them once.
	RefreshInterval metav1.Duration `json:"refreshInterval,omitzero"`
	// Target is the Secret to write.
	Target Target `json:"target,omitzero"`
	// Data maps one remote value to one key of the Secret.
	Data []Data `json:"data,omitempty"`
	// DataFrom copies every property of a remote value as keys of the Secret.
	DataFrom []RemoteRef `json:"dataFrom,omitempty"`
}

// Target describes the Secret that the values are written to.
type Target struct {
	// Name of the Secret. Defaults to the name of the ExternalSecret.
	Name string `json:"name,omitempty"`
	// CreationPolicy says who owns the Secret.
	CreationPolicy string `json:"creationPolicy,omitempty"`
	// DeletionPolicy says what happens to the Secret when the remote value is gone.
	DeletionPolicy string `json:"deletionPolicy,omitempty"`
	// Template renders the keys of the Secret from the remote values.
	Template map[string]string `json:"template,omitempty"`
	// Immutable makes the Secret immutable once written.
	Immutable bool `json:"immutable,omitempty"`
}

// Data maps one remote value to one key of the Secret.
type Data struct {
	// SecretKey is the key of the Secret that receives the value.
	SecretKey string `json:"secretKey"`
	// RemoteRef is the remote value to copy.
	RemoteRef RemoteRef `json:"remoteRef"`
}

// RemoteRef points at a value in the SecretStore.
type RemoteRef struct {
	// Key is the name of the remote value.
	Key string `json:"key"`
	// Property is the field to read inside the remote value.
	Property string `json:"property,omitempty"`
	// Version is the version of the remote value. When empty, the latest one is read.
	Version string `json:"version,omitempty"`
}

// ExternalSecretStatus is the observed state of an ExternalSecret.
type ExternalSecretStatus struct {
	// RefreshTime is when the values were last read.
	RefreshTime metav1.Time `json:"refreshTime,omitzero"`
	operator.Status
}

func (s *ExternalSecretSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.SecretStoreRef, schema.Required()),
		schema.Field(&s.RefreshInterval, schema.Default("1h")),
		schema.Field(&s.Target.CreationPolicy, schema.In("Owner", "Orphan", "Merge", "None"), schema.Default("Owner")),
		schema.Field(&s.Target.DeletionPolicy, schema.In("Delete", "Merge", "Retain"), schema.Default("Retain")),
		schema.Each(&s.Data, func(d *Data) schema.Rules {
			return schema.For(d, schema.Field(&d.RemoteRef.Property, schema.Required()))
		}),
		schema.CEL("(has(self.data) ? size(self.data) : 0) + (has(self.dataFrom) ? size(self.dataFrom) : 0) > 0", "data or dataFrom is required"),
	)
}

// TargetName returns the name of the Secret to write.
func (e *ExternalSecret) TargetName() string {
	if e.Spec.Target.Name != "" {
		return e.Spec.Target.Name
	}
	return e.Name
}

func (*ExternalSecret) ShortNames() []string { return []string{"es"} }

func init() {
	operator.Register(GroupVersion, &ExternalSecret{})
}
