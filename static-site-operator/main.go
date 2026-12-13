// The static-site-operator command runs the static site operator.
package main

import (
	"github.com/capstan-operator/capstan"

	"static-site-operator/bootstrap"
)

func main() {
	operator.Run(bootstrap.Options())
}
