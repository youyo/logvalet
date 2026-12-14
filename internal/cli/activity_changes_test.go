package cli

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/youyo/logvalet/internal/backlog"
	"github.com/youyo/logvalet/internal/domain"
)

func TestActivityChangesPaging(t *testing.T) {
	ctx := context.Background()
	client := backlog.NewMockClient()
	var opts backlog.ListActivitiesOptions
	var failure error
	rows := []domain.Activity{{ID: 4}}
	client.ListProjectActivitiesFunc = func(_ context.Context, key string, o backlog.ListActivitiesOptions) ([]domain.Activity, error) {
		if key != "OPS" {
			t.Fatal(key)
		}
		opts = o
		return rows, failure
	}
	cmd := ActivityChangesCmd{Project: "OPS", Init: true, Limit: 2}
	call := func() (changesResult, error) { return cmd.fetch(ctx, client, "https://EXAMPLE.org:443/") }
	first, err := call()
	if err != nil || first.Changes == nil || len(first.Changes) != 0 || first.HasMore || opts.Order != "desc" || opts.Count != 1 {
		t.Fatal(first, err, opts)
	}
	cmd.Init = false
	cmd.Cursor = first.NextCursor
	content := map[string]any{"key_id": float64(17), "changes": []any{map[string]any{"field": "status"}}}
	rows = []domain.Activity{{ID: 4}, {ID: 5, Type: 2, Content: content}, {ID: 6, Type: 3, Content: content}, {ID: 7, Type: 6}}
	page, err := cmd.fetch(ctx, client, "https://example.org")
	if err != nil || !page.HasMore || len(page.Changes) != 1 || opts.MinId != 4 || opts.Order != "asc" || opts.Count != 4 {
		t.Fatal(page, err, opts)
	}
	c := page.Changes[0]
	if c.IssueKey != "OPS-17" || c.Comments != 1 || !reflect.DeepEqual(c.ActivityIDs, []int64{5, 6}) || !reflect.DeepEqual(c.ChangedFields, []string{"status"}) {
		t.Fatal(c)
	}
	cmd.Cursor = page.NextCursor
	rows = rows[3:]
	next, err := call()
	if err != nil || opts.MinId != 6 || len(next.Changes) != 0 || next.NextCursor == cmd.Cursor || next.HasMore {
		t.Fatal(next, err, opts)
	}
	cmd.Cursor = next.NextCursor
	empty, err := call()
	if err != nil || empty.NextCursor != cmd.Cursor || opts.MinId != 7 {
		t.Fatal(empty, err)
	}
	failure = errors.New("offline")
	if got, err := call(); !errors.Is(err, failure) || got.NextCursor != "" {
		t.Fatal(got, err)
	}
	failure = nil
	if _, err := cmd.fetch(ctx, client, "https://other.org"); err == nil {
		t.Fatal("wrong origin")
	}
	cmd.Project = "DEV"
	if _, err := call(); err == nil {
		t.Fatal("wrong project")
	}
	cmd.Cursor = "invalid"
	if _, err := call(); err == nil {
		t.Fatal("invalid cursor")
	}
}

func TestActivityChangesBoundary(t *testing.T) {
	client := backlog.NewMockClient()
	var rows []domain.Activity
	client.ListProjectActivitiesFunc = func(context.Context, string, backlog.ListActivitiesOptions) ([]domain.Activity, error) {
		return rows, nil
	}
	cmd := ActivityChangesCmd{Init: true, Project: "OPS", Limit: 98}
	fetch := func() (changesResult, error) { return cmd.fetch(context.Background(), client, "https://example.org") }
	first, err := fetch()
	if err != nil || first.NextCursor == "" {
		t.Fatal(first, err)
	}
	cmd.Init = false
	cmd.Cursor = first.NextCursor
	for id := 1; id <= 100; id++ {
		rows = append(rows, domain.Activity{ID: int64(id), Type: 1, Content: map[string]any{"key_id": 1}})
	}
	page, err := fetch()
	if err != nil || !page.HasMore || len(page.Changes) != 1 || len(page.Changes[0].ActivityIDs) != 98 {
		t.Fatal(page, err)
	}
	cmd.Cursor = page.NextCursor
	rows = []domain.Activity{rows[97], rows[98], rows[98], rows[99]}
	page, err = fetch()
	if err != nil || page.HasMore || len(page.Changes) != 1 || !reflect.DeepEqual(page.Changes[0].ActivityIDs, []int64{99, 100}) {
		t.Fatal(page, err)
	}
	rows[1], rows[3] = rows[3], rows[1]
	if got, err := fetch(); err == nil || got.NextCursor != "" {
		t.Fatal(got, err)
	}
}

func TestActivityChangesRejectInvalidIssue(t *testing.T) {
	for _, key := range []string{"92", "ops", "../OPS"} {
		if activityProjectKey.MatchString(key) {
			t.Fatal(key)
		}
	}
	var result changesResult
	if err := result.add(map[string]int{}, domain.Activity{ID: 1, Type: 2}, "OPS", "https://example.org"); err == nil {
		t.Fatal("missing key_id")
	}
}
