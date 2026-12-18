package v1

import (
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/capstan-operator/capstan"
	"github.com/capstan-operator/capstan/schema"
)

// TokenKey is the key of the token Secret that holds the token.
const TokenKey = "token"

// SecretStore is a key-value API that holds the remote values.
type SecretStore struct {
	operator.Resource
	Spec SecretStoreSpec `json:"spec"`
}

func (s *SecretStore) DeepCopyObject() runtime.Object { return operator.Copy(s) }

// SecretStoreSpec is the desired state of a SecretStore.
type SecretStoreSpec struct {
	// Server is the base URL of the key-value API.
	Server string `json:"server"`
	// TokenSecretRef names the Secret whose "token" key authenticates to the API.
	TokenSecretRef string `json:"tokenSecretRef"`
}

func (s *SecretStoreSpec) Rules() schema.Rules {
	return schema.For(s,
		schema.Field(&s.Server, schema.Required(), schema.Pattern(`^https?://`)),
		schema.Field(&s.TokenSecretRef, schema.Required()),
	)
}

func (*SecretStore) ShortNames() []string { return []string{"ss"} }
