package externalsecret

import (
	"bytes"
	"maps"
	"strings"
	"text/template"

	corev1 "k8s.io/api/core/v1"

	v1 "external-secrets-operator/api/v1"
)

func targetSecret(es *v1.ExternalSecret, data map[string][]byte) *corev1.Secret {
	return &corev1.Secret{
		Name:      es.TargetName(),
		Data:      data,
		Immutable: new(es.Spec.Target.Immutable),
	}
}

func render(templates map[string]string, values map[string]string) (map[string][]byte, error) {
	data := map[string][]byte{}
	if len(templates) == 0 {
		for k, v := range values {
			data[k] = []byte(v)
		}
		return data, nil
	}

	for key, text := range templates {
		tmpl, err := template.New(key).Option("missingkey=error").Parse(text)
		if err != nil {
			return nil, err
		}
		var out strings.Builder
		if err := tmpl.Execute(&out, values); err != nil {
			return nil, err
		}
		data[key] = []byte(out.String())
	}

	return data, nil
}

func immutable(s *corev1.Secret) bool { return s.Immutable != nil && *s.Immutable }

func changed(existing *corev1.Secret, data map[string][]byte) bool {
	return !maps.EqualFunc(existing.Data, data, bytes.Equal)
}
