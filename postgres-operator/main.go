// The postgres-operator command runs the PostgreSQL operator.
package main

import (
	"github.com/capstan-operator/capstan"

	"postgres-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
