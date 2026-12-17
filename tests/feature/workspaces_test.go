package feature_test

import (
	"testing"

	"app/services"
	"app/store"
	"app/tests"
)

func TestOpeningAWorkspaceStartsOnlyWhatIsNotRunning(t *testing.T) {
	client := tests.SignedIn(t)
	dev := createShortcut(t, client, map[string]any{"name": "9router", "command": "sleep 1000"})
	shell := createShortcut(t, client, map[string]any{"name": "shell"})
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "Pagi", "shortcut_ids": []int64{dev.ID, shell.ID}}).
		AssertCreated().AssertJSONPath("shortcut_ids", []any{float64(dev.ID), float64(shell.ID)}).JSON[store.Workspace]()
	open := tests.URL("/workspaces/" + itoa(workspace.ID) + "/open")

	started := client.PostJSON(open, nil).AssertOK().JSON[[]store.TerminalSession]()
	if len(started) != 2 || !started[0].Alive || started[0].Name != "9router" || *started[1].WorkspaceID != workspace.ID {
		t.Fatalf("started = %+v", started)
	}
	client.PostJSON(open, nil).AssertOK().AssertJSONCount("", 0)

	sessions := services.From(client.Context()).Terminals
	if err := sessions.Kill(started[0].ID); err != nil {
		t.Fatal(err)
	}
	again := client.PostJSON(open, nil).AssertOK().JSON[[]store.TerminalSession]()
	if len(again) != 1 || again[0].ID != started[0].ID {
		t.Fatalf("reopened = %+v", again)
	}

	rows, _ := store.TerminalSessions(client.Context())
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want the stopped session restarted in place", len(rows))
	}
	used, _ := store.FindShortcut(client.Context(), dev.ID)
	if used.LastUsedAt == nil {
		t.Fatal("last_used_at not set")
	}
}

func TestDeletingAWorkspaceKeepsItsSessions(t *testing.T) {
	client := tests.SignedIn(t)
	shortcut := createShortcut(t, client, map[string]any{"name": "shell"})
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "Sore", "shortcut_ids": []int64{shortcut.ID}}).AssertCreated().JSON[store.Workspace]()
	started := client.PostJSON(tests.URL("/workspaces/"+itoa(workspace.ID)+"/open"), nil).AssertOK().JSON[[]store.TerminalSession]()

	client.Delete(tests.URL("/workspaces/" + itoa(workspace.ID))).AssertNoContent()
	client.PostJSON(tests.URL("/workspaces/"+itoa(workspace.ID)+"/open"), nil).AssertNotFound()

	row, err := store.FindTerminalSession(client.Context(), started[0].ID)
	if err != nil || row.WorkspaceID != nil {
		t.Fatalf("session after workspace delete = %+v, %v", row, err)
	}
	if !services.From(client.Context()).Terminals.Live()[row.ID] {
		t.Fatal("deleting the workspace stopped its session")
	}

	client.PostJSON(tests.URL("/workspaces/"+itoa(workspace.ID)+"/restore"), nil).AssertOK().AssertJSONPath("name", "Sore")
}

func TestWorkspaceInputIsValidated(t *testing.T) {
	client := tests.SignedIn(t)
	shortcut := createShortcut(t, client, map[string]any{"name": "a"})
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "W"}).AssertCreated().AssertJSONPath("shortcut_ids", []any{}).JSON[store.Workspace]()

	client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": ""}).AssertUnprocessable().AssertInvalid("name")
	client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "x", "shortcut_ids": []int64{999}}).AssertUnprocessable()
	client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "x", "shortcut_ids": []int64{shortcut.ID, shortcut.ID}}).AssertUnprocessable()
	client.PutJSON(tests.URL("/workspaces/"+itoa(workspace.ID)), map[string]any{"name": "W2", "shortcut_ids": []int64{shortcut.ID}}).
		AssertOK().AssertJSONPath("name", "W2").AssertJSONPath("shortcut_ids", []any{float64(shortcut.ID)})

	client.Delete(tests.URL("/shortcuts/" + itoa(shortcut.ID))).AssertNoContent()
	got, _ := store.FindWorkspace(client.Context(), workspace.ID)
	if len(got.ShortcutIDs) != 0 {
		t.Fatalf("a trashed shortcut is still listed: %v", got.ShortcutIDs)
	}
}

func TestSavingAWorkspaceKeepsTrashedMembers(t *testing.T) {
	client := tests.SignedIn(t)
	a := createShortcut(t, client, map[string]any{"name": "a"})
	b := createShortcut(t, client, map[string]any{"name": "b"})
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "W", "shortcut_ids": []int64{a.ID, b.ID}}).AssertCreated().JSON[store.Workspace]()

	client.Delete(tests.URL("/shortcuts/" + itoa(b.ID))).AssertNoContent()
	client.PutJSON(tests.URL("/workspaces/"+itoa(workspace.ID)), map[string]any{"name": "W", "shortcut_ids": []int64{a.ID}}).
		AssertOK().AssertJSONPath("shortcut_ids", []any{float64(a.ID)})
	client.PostJSON(tests.URL("/shortcuts/"+itoa(b.ID)+"/restore"), nil).AssertOK()

	found, err := store.FindWorkspace(client.Context(), workspace.ID)
	if err != nil || len(found.ShortcutIDs) != 2 {
		t.Fatalf("workspace after restoring a member = %+v, %v", found, err)
	}
}
