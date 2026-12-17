package feature_test

import (
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/store"
	"app/tests"
)

func createShortcut(t *testing.T, client *laraveltest.Client, body map[string]any) store.Shortcut {
	t.Helper()

	return client.PostJSON(tests.URL("/shortcuts"), body).AssertCreated().JSON[store.Shortcut]()
}

func TestShortcutsCanBeCreatedAndEdited(t *testing.T) {
	client := tests.SignedIn(t)
	home, _ := os.UserHomeDir()
	group := client.PostJSON(tests.URL("/groups"), map[string]any{"name": "Dev"}).AssertCreated().JSON[store.Group]()

	shortcut := createShortcut(t, client, map[string]any{
		"group_id": group.ID, "name": "chii", "command": "npm run chii", "cwd": "~",
		"env": map[string]string{"PORT": "8080"}, "keywords": "debug",
	})
	if shortcut.Cwd != home || shortcut.Env.V["PORT"] != "8080" || *shortcut.GroupID != group.ID || shortcut.Favorite {
		t.Fatalf("created %+v", shortcut)
	}

	client.PutJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)), map[string]any{"name": "chii dev", "command": "npm run chii -- --port 9000", "favorite": true}).
		AssertOK().AssertJSONPath("name", "chii dev").AssertJSONPath("favorite", true).AssertJSONPath("group_id", nil)
	client.PatchJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)), map[string]any{"favorite": false}).
		AssertOK().AssertJSONPath("favorite", false).AssertJSONPath("name", "chii dev")
	client.PatchJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)), map[string]any{"group_id": group.ID}).
		AssertOK().AssertJSONPath("group_id", float64(group.ID))
	client.PatchJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)), map[string]any{"sort": 7}).
		AssertOK().AssertJSONPath("sort", float64(7)).AssertJSONPath("group_id", float64(group.ID))
}

func TestShortcutInputIsValidated(t *testing.T) {
	client := tests.SignedIn(t)

	client.PostJSON(tests.URL("/shortcuts"), map[string]any{}).AssertUnprocessable().AssertInvalid("name")
	client.PostJSON(tests.URL("/shortcuts"), map[string]any{"name": "x", "cwd": "/definitely/missing"}).AssertUnprocessable().AssertInvalid("cwd")
	client.PostJSON(tests.URL("/shortcuts"), map[string]any{"name": "x", "env": map[string]string{"1BAD": "v"}}).AssertUnprocessable().AssertInvalid("env")
	client.PostJSON(tests.URL("/shortcuts"), map[string]any{"name": "x", "group_id": 999}).AssertUnprocessable().AssertInvalid("group_id")
	client.PatchJSON(tests.URL("/shortcuts/999"), map[string]any{"favorite": true}).AssertNotFound()
}

func TestDeletedShortcutsGoToTheTrashAndComeBack(t *testing.T) {
	client := tests.SignedIn(t)
	shortcut := createShortcut(t, client, map[string]any{"name": "vim notes", "command": "vim notes.md"})

	client.Delete(tests.URL("/shortcuts/" + itoa(shortcut.ID))).AssertNoContent()
	client.Delete(tests.URL("/shortcuts/" + itoa(shortcut.ID))).AssertNotFound()
	client.PutJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)), map[string]any{"name": "x"}).AssertNotFound()

	trash, err := store.DeletedShortcuts(client.Context())
	if err != nil || len(trash) != 1 || trash[0].ID != shortcut.ID {
		t.Fatalf("trash = %v, %v", trash, err)
	}

	client.PostJSON(tests.URL("/shortcuts/"+itoa(shortcut.ID)+"/restore"), nil).AssertOK().AssertJSONPath("deleted_at", nil)
	live, _ := store.Shortcuts(client.Context())
	if len(live) != 1 {
		t.Fatalf("live shortcuts = %d", len(live))
	}
}

func TestBulkChangesApplyToEveryShortcut(t *testing.T) {
	client := tests.SignedIn(t)
	group := client.PostJSON(tests.URL("/groups"), map[string]any{"name": "SSH"}).AssertCreated().JSON[store.Group]()
	var ids []int64
	for _, name := range []string{"a", "b", "c"} {
		ids = append(ids, createShortcut(t, client, map[string]any{"name": name}).ID)
	}

	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": ids[:2], "action": "favorite"}).AssertNoContent()
	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": ids, "action": "move", "group_id": group.ID}).AssertNoContent()
	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": ids[2:], "action": "delete"}).AssertNoContent()

	live, _ := store.Shortcuts(client.Context())
	if len(live) != 2 || !live[0].Favorite || !live[1].Favorite || *live[0].GroupID != group.ID {
		t.Fatalf("live = %+v", live)
	}

	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": []int64{}, "action": "delete"}).AssertUnprocessable()
	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": ids, "action": "explode"}).AssertUnprocessable()
	client.PostJSON(tests.URL("/shortcuts/bulk"), map[string]any{"ids": make([]int64, 501), "action": "delete"}).AssertUnprocessable()
}

func TestDeletingAGroupKeepsItsShortcuts(t *testing.T) {
	client := tests.SignedIn(t)
	group := client.PostJSON(tests.URL("/groups"), map[string]any{"name": "Servers"}).AssertCreated().JSON[store.Group]()
	shortcut := createShortcut(t, client, map[string]any{"name": "prod", "command": "tsh ssh prod", "group_id": group.ID})

	client.PutJSON(tests.URL("/groups/"+itoa(group.ID)), map[string]any{"name": "Servers 2", "collapsed": true}).
		AssertOK().AssertJSONPath("name", "Servers 2").AssertJSONPath("collapsed", true)
	client.Delete(tests.URL("/groups/" + itoa(group.ID))).AssertNoContent()
	client.PostJSON(tests.URL("/shortcuts"), map[string]any{"name": "x", "group_id": group.ID}).AssertUnprocessable().AssertInvalid("group_id")

	moved, err := store.FindShortcut(client.Context(), shortcut.ID)
	if err != nil || moved.GroupID != nil {
		t.Fatalf("shortcut after group delete = %+v, %v", moved, err)
	}

	client.PostJSON(tests.URL("/groups/"+itoa(group.ID)+"/restore"), nil).AssertOK().AssertJSONPath("name", "Servers 2")
	back, err := store.FindShortcut(client.Context(), shortcut.ID)
	if err != nil || back.GroupID == nil || *back.GroupID != group.ID {
		t.Fatalf("shortcut after group restore = %+v, %v", back, err)
	}
}
