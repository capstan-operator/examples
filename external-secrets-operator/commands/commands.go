// Package commands holds the console commands of the operator.
package commands

import "github.com/capstan-operator/capstan"

var All = []operator.Command{
	fakeAPI{},
}
