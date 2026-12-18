package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// TokenKey is the key of the token Secret that holds the token.
const TokenKey = "token"

// ProviderConfig says where the provider is and which Secret holds its token.
type ProviderConfig struct {
	operator.Resource
	Spec ProviderConfigSpec `json:"spec"`
}

func (p *ProviderConfig) DeepCopyObject() runtime.Object { return operator.Copy(p) }

// ProviderConfigSpec is the desired state of a ProviderConfig.
type ProviderConfigSpec struct {
	// Endpoint is the base URL of the provider API.
	Endpoint string `json:"endpoint"`
	// SecretRef names the Secret whose "token" key authenticates to the provider.
	SecretRef string `json:"secretRef"`
}

func (s *ProviderConfigSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Endpoint, schema.Required(), schema.Pattern(`^https?://`)),
		schema.Field(&s.SecretRef, schema.Required()),
	)
}
