// The external-secrets-operator command runs the operator that copies remote secret values into Secrets.
package main

import (
	"github.com/capstan-operator/capstan"

	"external-secrets-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
