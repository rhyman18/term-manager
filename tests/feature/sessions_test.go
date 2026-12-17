package feature_test

import (
	"testing"
	"uuid"

	"go.laravel.com/laraveltest"

	"app/actions"
	"app/services"
	"app/store"
	"app/tests"
)

func startSession(t *testing.T, client *laraveltest.Client, body map[string]any) store.TerminalSession {
	t.Helper()

	return client.PostJSON(tests.URL("/sessions"), body).AssertCreated().JSON[store.TerminalSession]()
}

func TestSessionsStartFromShortcutsOrAsAShell(t *testing.T) {
	client := tests.SignedIn(t)
	shortcut := createShortcut(t, client, map[string]any{"name": "chii", "command": "sleep 1000"})
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "W"}).AssertCreated().JSON[store.Workspace]()

	shell := startSession(t, client, map[string]any{})
	if shell.Name != "Shell" || !shell.Alive || shell.WorkspaceID != nil || shell.ShortcutID != nil {
		t.Fatalf("shell = %+v", shell)
	}
	chii := startSession(t, client, map[string]any{"shortcut_id": shortcut.ID, "workspace_id": workspace.ID})
	if chii.Name != "chii" || chii.Command != "sleep 1000" || *chii.WorkspaceID != workspace.ID || chii.Position != shell.Position+1 {
		t.Fatalf("chii = %+v", chii)
	}
	if used, _ := store.FindShortcut(client.Context(), shortcut.ID); used.LastUsedAt == nil {
		t.Fatal("last_used_at not set")
	}

	client.PostJSON(tests.URL("/sessions"), map[string]any{"shortcut_id": 999}).AssertUnprocessable().AssertInvalid("shortcut_id")
	client.Delete(tests.URL("/workspaces/" + itoa(workspace.ID))).AssertNoContent()
	client.PostJSON(tests.URL("/sessions"), map[string]any{"workspace_id": workspace.ID}).AssertUnprocessable().AssertInvalid("workspace_id")
}

func TestSessionsCanBeRenamedAndMoved(t *testing.T) {
	client := tests.SignedIn(t)
	workspace := client.PostJSON(tests.URL("/workspaces"), map[string]any{"name": "W"}).AssertCreated().JSON[store.Workspace]()
	session := startSession(t, client, map[string]any{})
	path := tests.URL("/sessions/" + session.ID)

	client.PatchJSON(path, map[string]any{"name": "logs", "workspace_id": workspace.ID}).
		AssertOK().AssertJSONPath("name", "logs").AssertJSONPath("workspace_id", float64(workspace.ID)).AssertJSONPath("alive", true)
	client.PatchJSON(path, map[string]any{"workspace_id": nil}).AssertOK().AssertJSONPath("workspace_id", nil).AssertJSONPath("name", "logs")
	client.PatchJSON(path, map[string]any{"workspace_id": 999}).AssertUnprocessable()
	client.PatchJSON(tests.URL("/sessions/"+uuid.New().String()), map[string]any{"name": "x"}).AssertNotFound()
}

func TestStoppedSessionsRestartAndRestore(t *testing.T) {
	client := tests.SignedIn(t)
	sessions := services.From(client.Context()).Terminals
	a := startSession(t, client, map[string]any{})
	b := startSession(t, client, map[string]any{})

	sessions.KillMany([]string{a.ID, b.ID})
	client.PostJSON(tests.URL("/sessions/"+a.ID+"/restart"), nil).AssertOK().AssertJSONPath("alive", true).AssertJSONPath("id", a.ID)

	restored := client.PostJSON(tests.URL("/sessions/restore"), nil).AssertOK().JSON[[]store.TerminalSession]()
	if len(restored) != 1 || restored[0].ID != b.ID || !restored[0].Alive || restored[0].Stopped {
		t.Fatalf("restored = %+v", restored)
	}
	listed, _ := actions.ListSessions(client.Context(), sessions)
	if len(listed) != 2 || !listed[0].Alive || !listed[1].Alive {
		t.Fatalf("listed = %+v", listed)
	}
}

func TestSessionsFromBeforeARestartAreStoppedUntilRestored(t *testing.T) {
	client := tests.SignedIn(t)
	row, err := store.InsertTerminalSession(client.Context(), store.TerminalSession{ID: uuid.New().String(), Name: "Shell"})
	if err != nil {
		t.Fatal(err)
	}

	client.Get(tests.URL("/")).AssertOK().AssertInertia("Dashboard").AssertProp("sessions.0.stopped", true).AssertProp("sessions.0.alive", false)
	restored := client.PostJSON(tests.URL("/sessions/restore"), nil).AssertOK().JSON[[]store.TerminalSession]()
	if len(restored) != 1 || restored[0].ID != row.ID || !restored[0].Alive || restored[0].Stopped {
		t.Fatalf("restored = %+v", restored)
	}
}

func TestClosingSessionsStopsOnlyTheChosenOnes(t *testing.T) {
	client := tests.SignedIn(t)
	sessions := services.From(client.Context()).Terminals
	shortcut := createShortcut(t, client, map[string]any{"name": "dev", "command": "sleep 1000"})
	a := startSession(t, client, map[string]any{"shortcut_id": shortcut.ID})
	b := startSession(t, client, map[string]any{})
	c := startSession(t, client, map[string]any{})

	res := client.PostJSON(tests.URL("/sessions/close"), map[string]any{"ids": []string{a.ID, b.ID, uuid.New().String()}}).AssertOK()
	res.AssertJSONCount("closed", 2).AssertJSONPath("relaunch.0.shortcut_id", float64(shortcut.ID)).AssertJSONPath("relaunch.0.command", "sleep 1000")

	live := sessions.Live()
	if live[a.ID] || live[b.ID] || !live[c.ID] {
		t.Fatalf("live = %v", live)
	}
	rows, _ := store.TerminalSessions(client.Context())
	if len(rows) != 1 || rows[0].ID != c.ID {
		t.Fatalf("rows = %+v", rows)
	}

	client.PostJSON(tests.URL("/sessions/close"), map[string]any{"ids": []string{}}).AssertUnprocessable()
	client.PostJSON(tests.URL("/sessions/close"), map[string]any{"ids": []string{"not-a-uuid"}}).AssertUnprocessable()
	client.PostJSON(tests.URL("/sessions/close"), map[string]any{"ids": []string{c.ID, c.ID}}).AssertUnprocessable()
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.New().String()
	}
	client.PostJSON(tests.URL("/sessions/close"), map[string]any{"ids": many}).AssertUnprocessable()
}

func TestOrderingSessionsSetsTheirPositions(t *testing.T) {
	client := tests.SignedIn(t)
	a := startSession(t, client, map[string]any{})
	b := startSession(t, client, map[string]any{})
	c := startSession(t, client, map[string]any{})

	client.PutJSON(tests.URL("/sessions/order"), map[string]any{"ids": []string{c.ID, a.ID, uuid.New().String(), b.ID}}).AssertNoContent()

	rows, _ := store.TerminalSessions(client.Context())
	if len(rows) != 3 || rows[0].ID != c.ID || rows[1].ID != a.ID || rows[2].ID != b.ID {
		t.Fatalf("rows = %+v", rows)
	}

	client.PutJSON(tests.URL("/sessions/order"), map[string]any{"ids": []string{}}).AssertUnprocessable()
	client.PutJSON(tests.URL("/sessions/order"), map[string]any{"ids": []string{"not-a-uuid"}}).AssertUnprocessable()
	client.PutJSON(tests.URL("/sessions/order"), map[string]any{"ids": []string{a.ID, a.ID}}).AssertUnprocessable()
	many := make([]string, 101)
	for i := range many {
		many[i] = uuid.New().String()
	}
	client.PutJSON(tests.URL("/sessions/order"), map[string]any{"ids": many}).AssertUnprocessable()
}
