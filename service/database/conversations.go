package database

import (
	"database/sql"
	"fmt"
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

// CreateDirectConversation creates a 1-on-1 conversation between two users.
// if a conversation already exists between these two users, returns the existing conversation ID.
func (db *appdbimpl) CreateDirectConversation(userID1 int, userID2 int) (string, error) {
	// check if conversation already exists between these two users
	var existingConvID string
	query := `
		SELECT cm1.conversation_id 
		FROM conversation_members cm1
		JOIN conversation_members cm2 ON cm1.conversation_id = cm2.conversation_id
		JOIN conversations c ON c.id = cm1.conversation_id
		WHERE c.kind = 'direct'
		  AND cm1.user_id = ? 
		  AND cm2.user_id = ?
		  AND (SELECT COUNT(*) FROM conversation_members WHERE conversation_id = cm1.conversation_id) = 2
		LIMIT 1
	`
	err := db.c.QueryRow(query, userID1, userID2).Scan(&existingConvID)
	if err == nil {
		// conversation already exists
		return existingConvID, nil
	}
	if err != sql.ErrNoRows {
		// unexpected error
		return "", err
	}

	// verify that target user exists
	var exists int
	err = db.c.QueryRow("SELECT 1 FROM users WHERE id = ?", userID2).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", sql.ErrNoRows // target user not found
		}
		return "", err
	}

	// create new conversation
	convID := fmt.Sprintf("c_%d", time.Now().UnixNano())

	tx, err := db.c.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// insert conversation
	_, err = tx.Exec(`
		INSERT INTO conversations (id, kind, title, last_message_at, last_snippet)
		VALUES (?, 'direct', '', datetime('now'), '')
	`, convID)
	if err != nil {
		return "", err
	}

	// add both users as members
	_, err = tx.Exec(`
		INSERT INTO conversation_members (conversation_id, user_id)
		VALUES (?, ?), (?, ?)
	`, convID, userID1, convID, userID2)
	if err != nil {
		return "", err
	}

	if err = tx.Commit(); err != nil {
		return "", err
	}

	return convID, nil
}

// CreateGroupConversation creates a group conversation with the specified name and members.
// the creator is automatically added as a member
func (db *appdbimpl) CreateGroupConversation(creatorID int, groupName string, memberIDs []int) (string, error) {
	convID := fmt.Sprintf("c_%d", time.Now().UnixNano())

	tx, err := db.c.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	// insert conversation
	_, err = tx.Exec(`
		INSERT INTO conversations (id, kind, title, last_message_at, last_snippet)
		VALUES (?, 'group', ?, datetime('now'), '')
	`, convID, groupName)
	if err != nil {
		return "", err
	}

	// add creator as member
	_, err = tx.Exec(`
		INSERT INTO conversation_members (conversation_id, user_id)
		VALUES (?, ?)
	`, convID, creatorID)
	if err != nil {
		return "", err
	}

	// add other members
	for _, memberID := range memberIDs {
		if memberID != creatorID { // avoid duplicates
			// verify member exists
			var exists int
			err = tx.QueryRow("SELECT 1 FROM users WHERE id = ?", memberID).Scan(&exists)
			if err != nil {
				if err == sql.ErrNoRows {
					continue // skip non-existent users
				}
				return "", err
			}

			_, err = tx.Exec(`
				INSERT INTO conversation_members (conversation_id, user_id)
				VALUES (?, ?)
			`, convID, memberID)
			if err != nil {
				return "", err
			}
		}
	}

	if err = tx.Commit(); err != nil {
		return "", err
	}

	return convID, nil
}
