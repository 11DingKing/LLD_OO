package workflowquery

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Filter struct {
	Namespace, State, Owner, AfterID string
	UpdatedAfter, UpdatedBefore      *time.Time
	Limit                            int
}
type Item struct {
	Namespace, ID, State, Owner string
	Version                     int64
	UpdatedAt                   time.Time
}
type Page struct {
	Items      []Item
	Total      int
	NextCursor string
}
type Queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func List(ctx context.Context, db Queryer, filter Filter) (Page, error) {
	where, args, err := whereClause(filter)
	if err != nil {
		return Page{}, err
	}
	var total int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM workflow_items`+where, args...).Scan(&total); err != nil {
		return Page{}, fmt.Errorf("count workflows: %w", err)
	}
	limit := filter.Limit
	if limit == 0 {
		limit = 50
	}
	queryArgs := append(append([]any{}, args...), limit+1)
	rows, err := db.QueryContext(ctx, `SELECT namespace,item_id,state,owner,version,updated_at FROM workflow_items`+where+` ORDER BY namespace,item_id LIMIT ?`, queryArgs...)
	if err != nil {
		return Page{}, fmt.Errorf("list workflows: %w", err)
	}
	defer rows.Close()
	items := make([]Item, 0, limit+1)
	for rows.Next() {
		var item Item
		var updated string
		if err := rows.Scan(&item.Namespace, &item.ID, &item.State, &item.Owner, &item.Version, &updated); err != nil {
			return Page{}, err
		}
		item.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updated)
		items = append(items, item)
	}
	page := Page{Items: items, Total: total}
	if len(items) > limit {
		page.NextCursor = items[limit-1].ID
		page.Items = items[:limit]
	}
	return page, rows.Err()
}
func whereClause(filter Filter) (string, []any, error) {
	if filter.Limit < 0 || filter.Limit > 500 {
		return "", nil, fmt.Errorf("limit out of range")
	}
	clauses := []string{}
	args := []any{}
	add := func(clause string, value any) { clauses = append(clauses, clause); args = append(args, value) }
	if value := strings.TrimSpace(filter.Namespace); value != "" {
		add("namespace=?", value)
	}
	if value := strings.TrimSpace(filter.State); value != "" {
		add("state=?", value)
	}
	if value := strings.TrimSpace(filter.Owner); value != "" {
		add("owner=?", value)
	}
	if value := strings.TrimSpace(filter.AfterID); value != "" {
		add("item_id>?", value)
	}
	if filter.UpdatedAfter != nil {
		add("updated_at>=?", filter.UpdatedAfter.UTC().Format(time.RFC3339Nano))
	}
	if filter.UpdatedBefore != nil {
		add("updated_at<?", filter.UpdatedBefore.UTC().Format(time.RFC3339Nano))
	}
	if len(clauses) == 0 {
		return "", args, nil
	}
	return " WHERE " + strings.Join(clauses, " AND "), args, nil
}
