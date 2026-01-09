package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Conversation kind constants to avoid repeating string literals
const (
	ConversationKindDirect = "direct"
	ConversationKindGroup  = "group"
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
	// For direct chats with empty/placeholder title, derive it from the other participant's username
	// For direct chats, also surface the other participant's photo as the conversation photo
	query := `SELECT c.id, c.kind,
	CASE
	  WHEN c.kind = 'direct' AND (c.title IS NULL OR TRIM(c.title) = '') THEN (
	    SELECT u.name FROM users u
	    JOIN conversation_members cm2 ON cm2.user_id = u.id
	    WHERE cm2.conversation_id = c.id AND cm2.user_id != m.user_id
	    LIMIT 1
	  )
	  ELSE c.title
	END AS title,
	CASE
	  WHEN c.kind = 'direct' THEN (
	    SELECT u.photo_url FROM users u
	    JOIN conversation_members cm2 ON cm2.user_id = u.id
	    WHERE cm2.conversation_id = c.id AND cm2.user_id != m.user_id
	    LIMIT 1
	  )
	  ELSE c.photo_url
	END AS photo_url,
	c.last_message_at, c.last_snippet
	FROM conversations c
	JOIN conversation_members m ON m.conversation_id = c.id
	WHERE m.user_id = ?
	  AND (
	    c.kind = 'group' -- keep groups even if empty
	    OR (COALESCE(TRIM(c.last_snippet), '') <> '' AND c.last_message_at IS NOT NULL) -- direct with content
	  )
	ORDER BY c.last_message_at DESC
	LIMIT ? OFFSET ?`

	// execute the query
	rows, err := db.c.Query(query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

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

// ClearConversationPreview removes last_message_at and last_snippet metadata for a conversation.
// Useful when all messages have been deleted so the conversation should be considered empty.
func (db *appdbimpl) ClearConversationPreview(conversationID string) error {
	_, err := db.c.Exec(`UPDATE conversations SET last_message_at = NULL, last_snippet = '' WHERE id = ?`, conversationID)
	return err
}

// GetConversationSummary returns a single conversation summary for the given conversation ID and user.
func (db *appdbimpl) GetConversationSummary(conversationID string, userID int) (ConversationSummary, error) {
	// verify user is a member
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ConversationSummary{}, sql.ErrNoRows
		}
		return ConversationSummary{}, err
	}

	// query to get the conversation details
	// For direct chats with empty/placeholder title, derive it from the other participant's username
	// For direct chats, also surface the other participant's photo as the conversation photo
	query := `SELECT c.id, c.kind,
	CASE
	  WHEN c.kind = 'direct' AND (c.title IS NULL OR TRIM(c.title) = '') THEN (
	    SELECT u.name FROM users u
	    JOIN conversation_members cm2 ON cm2.user_id = u.id
	    WHERE cm2.conversation_id = c.id AND cm2.user_id != ?
	    LIMIT 1
	  )
	  ELSE c.title
	END AS title,
	CASE
	  WHEN c.kind = 'direct' THEN (
	    SELECT u.photo_url FROM users u
	    JOIN conversation_members cm2 ON cm2.user_id = u.id
	    WHERE cm2.conversation_id = c.id AND cm2.user_id != ?
	    LIMIT 1
	  )
	  ELSE c.photo_url
	END AS photo_url,
	c.last_message_at, c.last_snippet
	FROM conversations c
	WHERE c.id = ?`

	var id string
	var kind sql.NullString
	var title sql.NullString
	var photo sql.NullString
	var lastAt sql.NullString
	var lastSnippet sql.NullString

	if err := db.c.QueryRow(query, userID, userID, conversationID).Scan(&id, &kind, &title, &photo, &lastAt, &lastSnippet); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ConversationSummary{}, sql.ErrNoRows
		}
		return ConversationSummary{}, err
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
		} else if tt, err2 := time.Parse("2006-01-02 15:04:05", lastAt.String); err2 == nil {
			cs.LastMessageAt = tt
		}
	}
	if lastSnippet.Valid {
		cs.LastSnippet = lastSnippet.String
	}
	cs.UnreadCount = 0

	return cs, nil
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
		// conversation already exists: refresh preview metadata so it surfaces again
		_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = datetime('now'), last_snippet = '[new conversation]' WHERE id = ?`, existingConvID)
		return existingConvID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		// unexpected error
		return "", err
	}

	// verify that target user exists
	var exists int
	err = db.c.QueryRow("SELECT 1 FROM users WHERE id = ?", userID2).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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
	defer func() { _ = tx.Rollback() }()

	// insert conversation with a placeholder snippet so it appears in lists
	_, err = tx.Exec(`
		INSERT INTO conversations (id, kind, title, last_message_at, last_snippet)
		VALUES (?, ?, '', datetime('now'), '[new conversation]')
	`, convID, ConversationKindDirect)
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
	defer func() { _ = tx.Rollback() }()

	// insert conversation
	_, err = tx.Exec(`
		INSERT INTO conversations (id, kind, title, last_message_at, last_snippet)
		VALUES (?, ?, ?, datetime('now'), '[new group]')
	`, convID, ConversationKindGroup, groupName)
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
				if errors.Is(err, sql.ErrNoRows) {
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

// LeaveGroup removes the given user from a group conversation if they are a member.
func (db *appdbimpl) LeaveGroup(conversationID string, userID int) error {
	// ensure conversation exists and is group
	var kind string
	if err := db.c.QueryRow(`SELECT kind FROM conversations WHERE id = ?`, conversationID).Scan(&kind); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}
	if kind != ConversationKindGroup {
		return sql.ErrNoRows
	}
	// ensure membership exists
	var exists int
	if err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, userID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}
	// delete membership
	_, err := db.c.Exec("DELETE FROM conversation_members WHERE conversation_id = ? AND user_id = ?", conversationID, userID)
	return err
}

// AddMembersToGroup adds one or more users (by username) to a group conversation if the actor is a member.
func (db *appdbimpl) AddMembersToGroup(conversationID string, actorID int, usernames []string) error {
	// ensure conversation exists and is a group
	var kind string
	if err := db.c.QueryRow(`SELECT kind FROM conversations WHERE id = ?`, conversationID).Scan(&kind); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}
	if kind != ConversationKindGroup {
		return sql.ErrNoRows
	}

	// ensure actor is a member
	var exists int
	if err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, actorID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}

	tx, err := db.c.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, uname := range usernames {
		// resolve username to id
		var uid int
		if err := tx.QueryRow("SELECT id FROM users WHERE name = ?", uname).Scan(&uid); err != nil {
			if err == sql.ErrNoRows {
				// skip unknown usernames
				continue
			}
			return err
		}
		// skip if already a member
		var m int
		err = tx.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, uid).Scan(&m)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err := tx.Exec("INSERT INTO conversation_members(conversation_id, user_id) VALUES(?,?)", conversationID, uid); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SetGroupName updates the title of a group conversation if the actor is a member.
func (db *appdbimpl) SetGroupName(conversationID string, actorID int, name string) error {
	// ensure conversation exists and is a group
	var kind string
	if err := db.c.QueryRow(`SELECT kind FROM conversations WHERE id = ?`, conversationID).Scan(&kind); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}
	if kind != ConversationKindGroup {
		return sql.ErrNoRows
	}

	// ensure actor is a member of the conversation
	var exists int
	if err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, actorID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}

	// update the conversation title
	_, err := db.c.Exec("UPDATE conversations SET title = ? WHERE id = ?", name, conversationID)
	return err
}

// SetGroupPhotoURL updates the photo_url of a group conversation if the actor is a member.
func (db *appdbimpl) SetGroupPhotoURL(conversationID string, actorID int, url string) error {
	// ensure conversation exists and is a group
	var kind string
	if err := db.c.QueryRow(`SELECT kind FROM conversations WHERE id = ?`, conversationID).Scan(&kind); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}
	if kind != ConversationKindGroup {
		return sql.ErrNoRows
	}

	// ensure actor is a member of the conversation
	var exists int
	if err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, actorID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return sql.ErrNoRows
		}
		return err
	}

	// update the conversation photo_url
	_, err := db.c.Exec("UPDATE conversations SET photo_url = ? WHERE id = ?", url, conversationID)
	return err
}

// GetGroup returns the details of a group conversation, including members and creator.
func (db *appdbimpl) GetGroup(conversationID string, actorID int) (Group, error) {
	// check conversation exists and is a group
	var title, photoUrl, kind string
	var createdAt time.Time
	if err := db.c.QueryRow(`SELECT title, photo_url, kind, last_message_at FROM conversations WHERE id = ?`, conversationID).Scan(&title, &photoUrl, &kind, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return Group{}, sql.ErrNoRows
		}
		return Group{}, err
	}
	if kind != ConversationKindGroup {
		return Group{}, sql.ErrNoRows
	}

	// ensure actor is a member
	var exists int
	if err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, actorID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return Group{}, sql.ErrNoRows
		}
		return Group{}, err
	}

	// get all members
	rows, err := db.c.Query(`SELECT u.id, u.name, u.photo_url FROM users u JOIN conversation_members m ON m.user_id = u.id WHERE m.conversation_id = ?`, conversationID)
	if err != nil {
		return Group{}, err
	}
	defer func() { _ = rows.Close() }()
	var members []User
	for rows.Next() {
		var uid, uname, uphoto string
		if err := rows.Scan(&uid, &uname, &uphoto); err != nil {
			return Group{}, err
		}
		members = append(members, User{UserId: uid, Name: uname, PhotoUrl: uphoto})
	}
	if err := rows.Err(); err != nil {
		return Group{}, err
	}

	// find the creator: the first member added
	var creatorID, creatorName, creatorPhoto string
	err = db.c.QueryRow(`SELECT u.id, u.name, u.photo_url FROM users u JOIN conversation_members m ON m.user_id = u.id WHERE m.conversation_id = ? ORDER BY m.rowid ASC LIMIT 1`, conversationID).Scan(&creatorID, &creatorName, &creatorPhoto)
	if err != nil {
		return Group{}, err
	}

	return Group{
		GroupId:   conversationID,
		Name:      title,
		PhotoUrl:  photoUrl,
		Members:   members,
		CreatedAt: createdAt,
		CreatedBy: User{UserId: creatorID, Name: creatorName, PhotoUrl: creatorPhoto},
	}, nil
}
