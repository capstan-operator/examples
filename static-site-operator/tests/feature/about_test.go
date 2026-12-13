package feature_test

import (
	"testing"

	"static-site-operator/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "static-site-operator").
		AssertRow("Group", "web.acme.io")
}
