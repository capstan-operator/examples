// The network-block-operator command runs the operator that blocks IP ranges with NetworkPolicies.
package main

import (
	"github.com/capstan-operator/capstan"

	"network-block-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
