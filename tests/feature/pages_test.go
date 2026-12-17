package feature_test

import (
	"testing"

	"app/services"
	"app/store"
	"app/tests"
)

func TestTheDashboardPicksTheWallView(t *testing.T) {
	client := tests.SignedIn(t)
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "W"}).AssertCreated().JSON[store.Workspace]()
	id := itoa(workspace.ID)

	client.Get(tests.URL("/")).AssertOK().AssertInertia("Dashboard").AssertProp("view", "all")
	client.Get(tests.URL("/?ws=none")).AssertOK().AssertProp("view", "none")
	client.Get(tests.URL("/?ws="+id)).AssertOK().AssertProp("view", id)
	client.Get(tests.URL("/?ws=999")).AssertOK().AssertProp("view", "all")

	client.PutJSON(tests.URL("/settings"), map[string]any{"wall_view": id}).AssertOK().AssertJSONPath("wall_view", id)
	client.Get(tests.URL("/")).AssertOK().AssertProp("view", id)
	client.Get(tests.URL("/?ws=bogus")).AssertOK().AssertProp("view", id)

	client.Delete(tests.URL("/workspaces/" + id)).AssertNoContent()
	client.Get(tests.URL("/")).AssertOK().AssertProp("view", "all")
}

func TestPagesShareSessionsWithTheirState(t *testing.T) {
	client := tests.SignedIn(t)
	shortcut := createShortcut(t, client, map[string]any{"name": "dev"})
	a := startSession(t, client, map[string]any{"shortcut_id": shortcut.ID})
	b := startSession(t, client, map[string]any{})
	sessions := services.From(client.Context()).Terminals
	sessions.Shutdown()

	page := client.Get(tests.URL("/")).AssertOK().AssertPropCount("sessions", 2).AssertPropCount("shortcuts", 1).
		AssertProp("settings.sidebar_shortcuts", 10).AssertPropMissing("settings.login_token")
	page.AssertProp("sessions.0.id", a.ID).AssertProp("sessions.0.alive", false).AssertProp("sessions.1.id", b.ID)
}

func TestTheManagePageFallsBackToShortcuts(t *testing.T) {
	client := tests.SignedIn(t)
	group := client.PostJSON(tests.URL("/groups"), map[string]any{"name": "Ops"}).AssertCreated().JSON[store.Group]()
	client.Delete(tests.URL("/groups/" + itoa(group.ID))).AssertNoContent()

	client.Get(tests.URL("/manage")).AssertOK().AssertInertia("Manage").AssertProp("tab", "shortcuts")
	client.Get(tests.URL("/manage?tab=trash")).AssertOK().AssertProp("tab", "trash").AssertPropCount("trash.groups", 1).AssertPropCount("groups", 0)
	client.Get(tests.URL("/manage?tab=nope")).AssertOK().AssertProp("tab", "shortcuts")
}

func TestSettingsAreValidated(t *testing.T) {
	client := tests.SignedIn(t)

	client.PutJSON(tests.URL("/settings"), map[string]any{"sidebar_workspaces": 7, "notifications": true, "alert_keywords": "error"}).AssertOK().
		AssertJSONPath("sidebar_workspaces", float64(7)).AssertJSONPath("notifications", true).AssertJSONPath("sidebar_shortcuts", float64(10))
	client.PutJSON(tests.URL("/settings"), map[string]any{"sidebar_workspaces": 0}).AssertUnprocessable().AssertInvalid("sidebar_workspaces")
	client.PutJSON(tests.URL("/settings"), map[string]any{"sidebar_shortcuts": 31}).AssertUnprocessable()
	client.PutJSON(tests.URL("/settings"), map[string]any{"wall_view": "drop table"}).AssertUnprocessable()
}

func TestSignedOutPagesShareNothing(t *testing.T) {
	client := tests.New(t)

	client.Get(tests.URL("/does-not-exist")).AssertNotFound().AssertPropMissing("sessions").AssertPropMissing("shortcuts")
}
