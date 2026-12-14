// The team-operator command runs the operator and its console commands.
package main

import (
	"github.com/capstan-operator/capstan"

	"team-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
