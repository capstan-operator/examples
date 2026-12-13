// The virtual-machine-operator command runs the operator that creates machines at an outside provider.
package main

import (
	"github.com/capstan-operator/capstan"

	"virtual-machine-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
