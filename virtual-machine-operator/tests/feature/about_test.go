package feature_test

import (
	"testing"

	"virtual-machine-operator/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "virtual-machine-operator").
		AssertRow("Group", "compute.acme.io")
}
