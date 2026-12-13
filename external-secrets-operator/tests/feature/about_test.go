package feature_test

import (
	"testing"

	"external-secrets-operator/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "external-secrets-operator").
		AssertRow("Group", "secrets.acme.io")
}
