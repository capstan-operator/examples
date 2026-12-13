package feature_test

import (
	"testing"

	"network-block-operator/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "network-block-operator").
		AssertRow("Group", "net.acme.io")
}
