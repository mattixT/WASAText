package database

import (
	"database/sql"
	"time"
)

// ListConversations returns conversation summaries for the given user, ordered by last_message_at desc.
func (db *appdbimpl) ListConversations(userID int, limit int, offset int) ([]ConversationSummary, error) {
	// fast check on limits
	if limit <= 0 {
		limit = 20
	}
	if limit > 150 {
		limit = 150
	}
	if offset < 0 {
		offset = 0
	}

	// query to get conversations for the user
	query := `SELECT c.id, c.kind, c.title, c.photo_url, c.last_message_at, c.last_snippet
	FROM conversations c
	JOIN conversation_members m ON m.conversation_id = c.id
	WHERE m.user_id = ?
	ORDER BY c.last_message_at DESC
	LIMIT ? OFFSET ?`

	// execute the query
	rows, err := db.c.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []ConversationSummary // array of conversation summaries
	for rows.Next() {
		var id string
		var kind sql.NullString
		var title sql.NullString
		var photo sql.NullString
		var lastAt sql.NullString
		var lastSnippet sql.NullString
		if err := rows.Scan(&id, &kind, &title, &photo, &lastAt, &lastSnippet); err != nil {
			return nil, err
		}
		cs := ConversationSummary{
			ConversationId: id,
		}
		if kind.Valid {
			cs.Kind = kind.String
		}
		if title.Valid {
			cs.Title = title.String
		}
		if photo.Valid {
			cs.PhotoUrl = photo.String
		}
		if lastAt.Valid {
			if t, err := time.Parse(time.RFC3339, lastAt.String); err == nil {
				cs.LastMessageAt = t
			} else {
				if tt, err2 := time.Parse("2006-01-02 15:04:05", lastAt.String); err2 == nil {
					cs.LastMessageAt = tt
				}
			}
		}
		if lastSnippet.Valid {
			cs.LastSnippet = lastSnippet.String
		}
		cs.UnreadCount = 0
		res = append(res, cs)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil // return the array of conversation summaries
}
