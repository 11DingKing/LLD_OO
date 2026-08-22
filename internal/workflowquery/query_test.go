package workflowquery

import (
	"context"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"testing"
)

func TestListUsesSameFiltersForItemsAndTotal(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`CREATE TABLE workflow_items(namespace TEXT,item_id TEXT,state TEXT,owner TEXT,version INTEGER,updated_at TEXT);INSERT INTO workflow_items VALUES('rail','a','active','alice',1,'2026-08-22T08:00:00Z'),('rail','b','active','alice',1,'2026-08-22T08:01:00Z'),('road','c','active','alice',1,'2026-08-22T08:02:00Z')`)
	if err != nil {
		t.Fatal(err)
	}
	page, err := List(context.Background(), db, Filter{Namespace: "rail", State: "active", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Total != 2 || page.NextCursor != "a" {
		t.Fatalf("page=%+v", page)
	}
	next, err := List(context.Background(), db, Filter{Namespace: "rail", State: "active", AfterID: page.NextCursor, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Items) != 1 || next.Items[0].ID != "b" || next.Total != 1 {
		t.Fatalf("next=%+v", next)
	}
}
func TestListRejectsUnsafeLimit(t *testing.T) {
	db, _ := sql.Open("sqlite3", ":memory:")
	defer db.Close()
	if _, err := List(context.Background(), db, Filter{Limit: 501}); err == nil {
		t.Fatal("unsafe limit accepted")
	}
}
