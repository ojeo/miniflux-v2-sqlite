// SPDX-FileCopyrightText: Copyright The Miniflux Authors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package storage // import "miniflux.app/v2/internal/storage"

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"miniflux.app/v2/internal/model"
	"miniflux.app/v2/internal/timezone"
)

// quoteIdent quotes a SQLite identifier (column/table name) with double quotes.
// It replaces any embedded double quote by doubling it, as required by SQLite.
func quoteIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// EntryQueryBuilder builds a SQL query to fetch entries.
type EntryQueryBuilder struct {
	store           *Storage
	args            []any
	conditions      []string
	sortExpressions []entrySortExpression
	limit           int
	offset          int
	fetchEnclosures bool
	excludeContent  bool
	searchActive    bool
}

type entrySortExpression struct {
	column     string
	direction  string
	expression string
}

// WithEnclosures fetches enclosures for each entry.
func (e *EntryQueryBuilder) WithEnclosures() *EntryQueryBuilder {
	e.fetchEnclosures = true
	return e
}

// WithoutContent excludes the content column from the query results,
// replacing it with an empty string. This significantly reduces data
// transfer on list pages where content is not displayed.
func (e *EntryQueryBuilder) WithoutContent() *EntryQueryBuilder {
	e.excludeContent = true
	return e
}

// WithSearchQuery adds a full-text search query to the condition.
//
// PostgreSQL's tsvector/websearch_to_tsquery is replaced by SQLite FTS5.
// Results are ordered by bm25(entries_fts) relevance rank first, then by
// the caller's regular sort expression.
func (e *EntryQueryBuilder) WithSearchQuery(query string) *EntryQueryBuilder {
	if query != "" {
		nArgs := len(e.args) + 1
		e.conditions = append(e.conditions, fmt.Sprintf("e.id IN (SELECT rowid FROM entries_fts WHERE entries_fts MATCH ?%d)", nArgs))
		e.args = append(e.args, query)

		// Prepend bm25 ranking as the primary sort expression for
		// relevance-ordered search results (replaces PostgreSQL ts_rank).
		e.sortExpressions = append([]entrySortExpression{{expression: "bm25(entries_fts)"}}, e.sortExpressions...)
		e.searchActive = true
	}
	return e
}

// WithStarred adds starred filter.
func (e *EntryQueryBuilder) WithStarred(starred bool) *EntryQueryBuilder {
	if starred {
		e.conditions = append(e.conditions, "e.starred is 1")
	} else {
		e.conditions = append(e.conditions, "e.starred is 0")
	}
	return e
}

// BeforeChangedDate adds a condition < changed_at.
//
// Time columns are stored as RFC3339 UTC TEXT (e.g., "2024-01-15T10:30:00Z").
// This format has the property that lexicographical order == chronological order,
// so direct string comparison is correct and can leverage B-tree indexes.
func (e *EntryQueryBuilder) BeforeChangedDate(date time.Time) *EntryQueryBuilder {
	n := len(e.args) + 1
	e.conditions = append(e.conditions, fmt.Sprintf("e.changed_at < ?%d", n))
	e.args = append(e.args, date.UTC().Format(time.RFC3339))
	return e
}

// AfterChangedDate adds a condition > changed_at.
func (e *EntryQueryBuilder) AfterChangedDate(date time.Time) *EntryQueryBuilder {
	n := len(e.args) + 1
	e.conditions = append(e.conditions, fmt.Sprintf("e.changed_at > ?%d", n))
	e.args = append(e.args, date.UTC().Format(time.RFC3339))
	return e
}

// BeforePublishedDate adds a condition < published_at.
//
// Time columns are stored as RFC3339 UTC TEXT (e.g., "2024-01-15T10:30:00Z").
// This format has the property that lexicographical order == chronological order,
// so direct string comparison is correct and can leverage B-tree indexes.
func (e *EntryQueryBuilder) BeforePublishedDate(date time.Time) *EntryQueryBuilder {
	n := len(e.args) + 1
	e.conditions = append(e.conditions, fmt.Sprintf("e.published_at < ?%d", n))
	e.args = append(e.args, date.UTC().Format(time.RFC3339))
	return e
}

// AfterPublishedDate adds a condition > published_at.
func (e *EntryQueryBuilder) AfterPublishedDate(date time.Time) *EntryQueryBuilder {
	n := len(e.args) + 1
	e.conditions = append(e.conditions, fmt.Sprintf("e.published_at > ?%d", n))
	e.args = append(e.args, date.UTC().Format(time.RFC3339))
	return e
}

// BeforeEntryID adds a condition < entryID.
func (e *EntryQueryBuilder) BeforeEntryID(entryID int64) *EntryQueryBuilder {
	if entryID != 0 {
		e.conditions = append(e.conditions, "e.id < ?"+strconv.Itoa(len(e.args)+1))
		e.args = append(e.args, entryID)
	}
	return e
}

// AfterEntryID adds a condition > entryID.
func (e *EntryQueryBuilder) AfterEntryID(entryID int64) *EntryQueryBuilder {
	if entryID != 0 {
		e.conditions = append(e.conditions, "e.id > ?"+strconv.Itoa(len(e.args)+1))
		e.args = append(e.args, entryID)
	}
	return e
}

// WithEntryIDs filter by entry IDs.
func (e *EntryQueryBuilder) WithEntryIDs(entryIDs ...int64) *EntryQueryBuilder {
	if len(entryIDs) == 1 {
		e.conditions = append(e.conditions, fmt.Sprintf("e.id = ?%d", len(e.args)+1))
		e.args = append(e.args, entryIDs[0])
	} else if len(entryIDs) > 1 {
		placeholders := make([]string, len(entryIDs))
		start := len(e.args) + 1
		for i, id := range entryIDs {
			placeholders[i] = "?" + strconv.Itoa(start+i)
			e.args = append(e.args, id)
		}
		e.conditions = append(e.conditions, fmt.Sprintf("e.id IN (%s)", strings.Join(placeholders, ", ")))
	}
	return e
}

// WithFeedID filter by feed ID.
func (e *EntryQueryBuilder) WithFeedID(feedID int64) *EntryQueryBuilder {
	if feedID > 0 {
		e.conditions = append(e.conditions, "e.feed_id = ?"+strconv.Itoa(len(e.args)+1))
		e.args = append(e.args, feedID)
	}
	return e
}

// WithCategoryID filter by category ID.
func (e *EntryQueryBuilder) WithCategoryID(categoryID int64) *EntryQueryBuilder {
	if categoryID > 0 {
		e.conditions = append(e.conditions, "f.category_id = ?"+strconv.Itoa(len(e.args)+1))
		e.args = append(e.args, categoryID)
	}
	return e
}

// WithStatuses filter by a list of entry statuses.
func (e *EntryQueryBuilder) WithStatuses(statuses ...string) *EntryQueryBuilder {
	if len(statuses) == 1 {
		e.conditions = append(e.conditions, fmt.Sprintf("e.status = ?%d", len(e.args)+1))
		e.args = append(e.args, statuses[0])
	} else if len(statuses) > 1 {
		placeholders := make([]string, len(statuses))
		start := len(e.args) + 1
		for i, s := range statuses {
			placeholders[i] = "?" + strconv.Itoa(start+i)
			e.args = append(e.args, s)
		}
		e.conditions = append(e.conditions, fmt.Sprintf("e.status IN (%s)", strings.Join(placeholders, ", ")))
	}
	return e
}

// WithTags filter by a list of entry tags. Entries must contain *all* of the
// given tags (this mirrors PostgreSQL's `tags @> ARRAY[...]`). Tags are stored
// as a JSON array in entries.tags, so we use json_each().
func (e *EntryQueryBuilder) WithTags(tags ...string) *EntryQueryBuilder {
	for _, tag := range tags {
		nArgs := len(e.args) + 1
		e.conditions = append(e.conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM json_each(e.tags) WHERE json_each.value = ?%d)", nArgs))
		e.args = append(e.args, tag)
	}
	return e
}

// WithoutStatus set the entry status that should not be returned.
func (e *EntryQueryBuilder) WithoutStatus(status string) *EntryQueryBuilder {
	if status != "" {
		e.conditions = append(e.conditions, "e.status <> ?"+strconv.Itoa(len(e.args)+1))
		e.args = append(e.args, status)
	}
	return e
}

// WithShareCode set the entry share code.
func (e *EntryQueryBuilder) WithShareCode(shareCode string) *EntryQueryBuilder {
	e.conditions = append(e.conditions, "e.share_code = ?"+strconv.Itoa(len(e.args)+1))
	e.args = append(e.args, shareCode)
	return e
}

// WithShareCodeNotEmpty adds a filter for non-empty share code.
func (e *EntryQueryBuilder) WithShareCodeNotEmpty() *EntryQueryBuilder {
	e.conditions = append(e.conditions, "e.share_code <> ''")
	return e
}

// WithSorting add a sort expression.
func (e *EntryQueryBuilder) WithSorting(column, direction string) *EntryQueryBuilder {
	switch {
	case strings.EqualFold(direction, "ASC"):
		direction = "ASC"
	case strings.EqualFold(direction, "DESC"):
		direction = "DESC"
	default:
		return e
	}

	e.sortExpressions = append(e.sortExpressions, entrySortExpression{column: column, direction: direction})
	return e
}

// WithLimit sets the limit. A non-positive limit is clamped to
// model.MaxEntryLimit so callers cannot request an unbounded result set.
func (e *EntryQueryBuilder) WithLimit(limit int) *EntryQueryBuilder {
	return e.WithLimitAndMaximum(limit, model.MaxEntryLimit)
}

// WithLimitAndMaximum sets the limit, capped at the given maximum.
// A non-positive limit is clamped to the maximum.
func (e *EntryQueryBuilder) WithLimitAndMaximum(limit, maximum int) *EntryQueryBuilder {
	if limit <= 0 || limit > maximum {
		limit = maximum
	}
	e.limit = limit
	return e
}

// WithOffset set the offset.
func (e *EntryQueryBuilder) WithOffset(offset int) *EntryQueryBuilder {
	if offset > 0 {
		e.offset = offset
	}
	return e
}

func (e *EntryQueryBuilder) WithGloballyVisible() *EntryQueryBuilder {
	e.conditions = append(e.conditions, "c.hide_globally IS 0")
	e.conditions = append(e.conditions, "f.hide_globally IS 0")
	return e
}

// CountEntries count the number of entries that match the condition.
func (e *EntryQueryBuilder) CountEntries() (count int, err error) {
	query := `
		SELECT count(*)
		FROM entries e
			JOIN feeds f ON f.id = e.feed_id
			JOIN categories c ON c.id = f.category_id
		WHERE ` + e.buildCondition()

	err = e.store.reader().QueryRow(query, e.args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("store: unable to count entries: %v", err)
	}

	return count, nil
}

// GetEntry returns a single entry that match the condition.
func (e *EntryQueryBuilder) GetEntry() (*model.Entry, error) {
	e.limit = 1
	entries, err := e.GetEntries()
	if err != nil {
		return nil, err
	}

	if len(entries) != 1 {
		return nil, nil
	}

	entries[0].Enclosures, err = e.store.EnclosuresByEntryID(entries[0].ID)
	if err != nil {
		return nil, err
	}

	return entries[0], nil
}

// GetEntries returns a list of entries that match the condition.
func (e *EntryQueryBuilder) GetEntries() (model.Entries, error) {
	return e.fetchEntries()
}

// GetEntriesWithCount returns a list of entries and the total count of matching
// rows, ignoring limit and offset.
//
// The count and the data are fetched in two separate queries.  This is
// intentionally done instead of a single count(*) OVER() window-function
// query because the window function forces SQLite to materialise the full
// result set before sorting and applying LIMIT, rendering the ORDER BY index
// useless.  The separate COUNT query can use a covering index (≈1 ms for
// tens of thousands of rows), while the data query can use the sort index
// naturally and stop after the first 100 rows.
func (e *EntryQueryBuilder) GetEntriesWithCount() (model.Entries, int, error) {
	total, err := e.CountEntries()
	if err != nil {
		return nil, 0, err
	}

	entries, err := e.GetEntries()
	if err != nil {
		return nil, 0, err
	}

	return entries, total, nil
}

// fetchEntries is the shared implementation for GetEntries.
func (e *EntryQueryBuilder) fetchEntries() (model.Entries, error) {
	sorting, err := e.buildSorting(false)
	if err != nil {
		return nil, err
	}

	ftsJoin := ""
	if e.searchActive {
		ftsJoin = `
		INNER JOIN entries_fts ON entries_fts.rowid = e.id`
	}

	query := `
		SELECT
			e.id,
			e.user_id,
			e.feed_id,
			e.hash,
			e.published_at,
			e.title,
			e.url,
			e.comments_url,
			e.author,
			e.share_code,
			` + e.contentColumn() + `,
			e.status,
			e.starred,
			e.reading_time,
			e.created_at,
			e.changed_at,
			e.tags,
			e.language,
			f.title as feed_title,
			f.feed_url,
			f.site_url,
			f.description,
			f.language,
			f.checked_at,
			f.category_id,
			c.title as category_title,
			c.hide_globally as category_hidden,
			f.scraper_rules,
			f.rewrite_rules,
			f.crawler,
			f.user_agent,
			f.cookie,
			f.hide_globally,
			f.no_media_player,
			f.webhook_url,
			fi.icon_id,
			i.external_id AS icon_external_id,
			u.timezone
		FROM
			entries e` + ftsJoin + `
		INNER JOIN
			feeds f ON f.id=e.feed_id
		INNER JOIN
			categories c ON c.id=f.category_id
		LEFT JOIN
			feed_icons fi ON fi.feed_id=f.id
		LEFT JOIN
			icons i ON i.id=fi.icon_id
		INNER JOIN
			users u ON u.id=e.user_id
		WHERE ` + e.buildCondition() + " " + sorting

	rows, err := e.store.reader().Query(query, e.args...)
	if err != nil {
		return nil, fmt.Errorf("store: unable to get entries: %v", err)
	}
	defer rows.Close()

	size := max(e.limit, 0)
	entries := make(model.Entries, 0, size)
	entryMap := make(map[int64]*model.Entry, size)
	entryIDs := make([]int64, 0, size)

	for rows.Next() {
		var iconID sql.NullInt64
		var externalIconID sql.NullString
		var tz string

		entry := model.NewEntry()

		var date, createdAt, changedAt, feedCheckedAt model.Time
		dest := []any{
			&entry.ID,
			&entry.UserID,
			&entry.FeedID,
			&entry.Hash,
			&date,
			&entry.Title,
			&entry.URL,
			&entry.CommentsURL,
			&entry.Author,
			&entry.ShareCode,
			&entry.Content,
			&entry.Status,
			model.BoolScanner{Target: &entry.Starred},
			&entry.ReadingTime,
			&createdAt,
			&changedAt,
			model.StringArrayScanner{Target: &entry.Tags},
			&entry.Language,
			&entry.Feed.Title,
			&entry.Feed.FeedURL,
			&entry.Feed.SiteURL,
			&entry.Feed.Description,
			&entry.Feed.Language,
			&feedCheckedAt,
			&entry.Feed.Category.ID,
			&entry.Feed.Category.Title,
			model.BoolScanner{Target: &entry.Feed.Category.HideGlobally},
			&entry.Feed.ScraperRules,
			&entry.Feed.RewriteRules,
			model.BoolScanner{Target: &entry.Feed.Crawler},
			&entry.Feed.UserAgent,
			&entry.Feed.Cookie,
			model.BoolScanner{Target: &entry.Feed.HideGlobally},
			model.BoolScanner{Target: &entry.Feed.NoMediaPlayer},
			&entry.Feed.WebhookURL,
			&iconID,
			&externalIconID,
			&tz,
		}

		err := rows.Scan(dest...)
		if err != nil {
			return nil, fmt.Errorf("store: unable to fetch entry row: %v", err)
		}

		entry.Date = date.Time
		entry.CreatedAt = createdAt.Time
		entry.ChangedAt = changedAt.Time
		entry.Feed.CheckedAt = feedCheckedAt.Time

		if entry.Tags == nil {
			entry.Tags = make([]string, 0)
		}

		if iconID.Valid && externalIconID.Valid && externalIconID.String != "" {
			entry.Feed.Icon.FeedID = entry.FeedID
			entry.Feed.Icon.IconID = iconID.Int64
			entry.Feed.Icon.ExternalIconID = externalIconID.String
		} else {
			entry.Feed.Icon.IconID = 0
		}

		// Make sure that timestamp fields contain timezone information (API)
		entry.Date = timezone.Convert(tz, entry.Date)
		entry.CreatedAt = timezone.Convert(tz, entry.CreatedAt)
		entry.ChangedAt = timezone.Convert(tz, entry.ChangedAt)
		entry.Feed.CheckedAt = timezone.Convert(tz, entry.Feed.CheckedAt)

		entry.Feed.ID = entry.FeedID
		entry.Feed.UserID = entry.UserID
		entry.Feed.Icon.FeedID = entry.FeedID
		entry.Feed.Category.UserID = entry.UserID

		entries = append(entries, entry)
		entryMap[entry.ID] = entry
		entryIDs = append(entryIDs, entry.ID)
	}

	if e.fetchEnclosures && len(entryIDs) > 0 {
		enclosures, err := e.store.EnclosuresByEntryIDs(entryIDs)
		if err != nil {
			return nil, fmt.Errorf("store: unable to fetch enclosures: %w", err)
		}

		for entryID, entryEnclosures := range enclosures {
			if entry, exists := entryMap[entryID]; exists {
				entry.Enclosures = entryEnclosures
			}
		}
	}

	return entries, nil
}

// GetEntryIDs returns a list of entry IDs that match the condition.
func (e *EntryQueryBuilder) GetEntryIDs() ([]int64, error) {
	sorting, err := e.buildSorting(true)
	if err != nil {
		return nil, err
	}

	ftsJoin := ""
	if e.searchActive {
		ftsJoin = `
		INNER JOIN entries_fts ON entries_fts.rowid = e.id`
	}

	query := `
		SELECT
			e.id
		FROM
			entries e` + ftsJoin + `
		LEFT JOIN
			feeds f
		ON
			f.id=e.feed_id
		LEFT JOIN
			categories c ON c.id=f.category_id
		WHERE ` + e.buildCondition() + " " + sorting

	rows, err := e.store.reader().Query(query, e.args...)
	if err != nil {
		return nil, fmt.Errorf("store: unable to get entries: %v", err)
	}
	defer rows.Close()

	var entryIDs []int64
	for rows.Next() {
		var entryID int64
		if err := rows.Scan(&entryID); err != nil {
			return nil, fmt.Errorf("store: unable to fetch entry row: %v", err)
		}
		entryIDs = append(entryIDs, entryID)
	}

	return entryIDs, nil
}

// GetEntryIDsWithCount returns a list of entry IDs and the total count of
// matching rows (ignoring limit/offset). It uses two queries: one to count
// all matching rows and one to fetch the paginated IDs.
func (e *EntryQueryBuilder) GetEntryIDsWithCount() ([]int64, int, error) {
	total, err := e.CountEntries()
	if err != nil {
		return nil, 0, err
	}

	entryIDs, err := e.GetEntryIDs()
	if err != nil {
		return nil, 0, err
	}

	return entryIDs, total, nil
}

func (e *EntryQueryBuilder) contentColumn() string {
	if e.excludeContent {
		return "'' AS content"
	}
	return "e.content"
}

func (e *EntryQueryBuilder) buildCondition() string {
	return strings.Join(e.conditions, " AND ")
}

func (e *EntryQueryBuilder) buildSorting(entryIDsOnly bool) (string, error) {
	sortExpressions := make([]string, 0, len(e.sortExpressions))
	for _, sorting := range e.sortExpressions {
		if sorting.expression != "" {
			sortExpressions = append(sortExpressions, sorting.expression)
			continue
		}

		column := quoteIdent(sorting.column)
		if entryIDsOnly {
			// ID-only queries cannot rely on the SELECT aliases used by GetEntries.
			switch sorting.column {
			case "id", "status", "changed_at", "published_at", "created_at", "title", "author":
				column = `"e".` + column
			case "category_title":
				column = `"c"."title"`
			case "category_id":
				column = `"f".` + column
			default:
				return "", fmt.Errorf("store: invalid entry ID sorting column: %q", sorting.column)
			}
		} else {
			// SQLite raises "ambiguous column name" when ORDER BY uses an
			// unqualified column shared by the joined tables (id, title, language).
			switch sorting.column {
			case "id", "title", "language":
				column = "e." + column
			}
		}
		sortExpressions = append(sortExpressions, column+" "+sorting.direction)
	}

	var parts string
	if len(sortExpressions) > 0 {
		parts += " ORDER BY " + strings.Join(sortExpressions, ", ")
	}

	if e.limit > 0 {
		parts += " LIMIT " + strconv.Itoa(e.limit)
	}

	if e.offset > 0 {
		parts += " OFFSET " + strconv.Itoa(e.offset)
	}

	return parts, nil
}

// NewEntryQueryBuilder returns a new EntryQueryBuilder.
func (s *Storage) NewEntryQueryBuilder(userID int64) *EntryQueryBuilder {
	return &EntryQueryBuilder{
		store:      s,
		args:       []any{userID},
		conditions: []string{"e.user_id = ?1"},
	}
}

// NewAnonymousQueryBuilder returns a new EntryQueryBuilder suitable for anonymous users.
func (s *Storage) NewAnonymousQueryBuilder() *EntryQueryBuilder {
	return &EntryQueryBuilder{
		store: s,
	}
}
