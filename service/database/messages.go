package database

import (
	"database/sql"
	"fmt"
	"time"
)

// ListMessages returns the messages for a conversation if the given user is a member.
// Results are ordered from newest to oldest (sent_at DESC). If before is provided, only messages
// with sent_at < before are returned.
func (db *appdbimpl) ListMessages(conversationID string, userID int, limit int, before *time.Time) ([]Message, error) {
	// Check membership
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, userID).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	// Build query
	var rows *sql.Rows
	var q string
	if before != nil {
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND m.sent_at < ?
		ORDER BY m.sent_at DESC
		LIMIT ?`
		rows, err = db.c.Query(q, conversationID, before.Format(time.RFC3339), limit)
	} else {
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ?
		ORDER BY m.sent_at DESC
		LIMIT ?`
		rows, err = db.c.Query(q, conversationID, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []Message
	for rows.Next() {
		var id string
		var conv string
		var senderID sql.NullInt64
		var senderName sql.NullString
		var sentAt sql.NullString
		var text sql.NullString
		var media sql.NullString
		if err := rows.Scan(&id, &conv, &senderID, &senderName, &sentAt, &text, &media); err != nil {
			return nil, err
		}
		m := Message{
			MessageId:      id,
			ConversationId: conv,
		}
		if senderID.Valid {
			m.SenderId = fmt.Sprintf("u_%d", senderID.Int64)
		}
		if senderName.Valid {
			m.SenderName = senderName.String
		}
		if sentAt.Valid {
			// try RFC3339, fallback to sqlite datetime
			if t, err := time.Parse(time.RFC3339, sentAt.String); err == nil {
				m.SentAt = t
			} else if tt, err2 := time.Parse("2006-01-02 15:04:05", sentAt.String); err2 == nil {
				m.SentAt = tt
			}
		}
		if text.Valid {
			m.Text = text.String
		}
		if media.Valid {
			m.MediaUrl = media.String
			m.Kind = "photo"
		} else {
			m.Kind = "text"
		}
		m.Status = "delivered"
		m.Reactions = []Reaction{}
		res = append(res, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}
