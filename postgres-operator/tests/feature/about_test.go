package feature_test

import (
	"testing"

	"postgres-operator/tests"
)

func TestAboutPrintsTheNameAndTheGroup(t *testing.T) {
	cluster := tests.New(t)

	cluster.Operator().Command("about").
		AssertSuccess().
		AssertRow("Name", "postgres-operator").
		AssertRow("Group", "db.acme.io")
}
