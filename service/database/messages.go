package database

import (
	"database/sql"
	"fmt"
	"time"
)

// ListMessages returns the messages for a conversation if the given user is a member.
// Results are ordered from newest to oldest. If 'before' is provided, only messages
// with sent_at < before are returned.
func (db *appdbimpl) ListMessages(conversationID string, userID int, limit int, before *time.Time) ([]Message, error) {
	// check if user is a member of the conversation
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

	// build query
	var rows *sql.Rows
	var q string
	if before != nil {
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url, m.reply_to_message_id, m.forwarded_from_message_id
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND m.sent_at < ?
		ORDER BY m.sent_at DESC
		LIMIT ?`
		rows, err = db.c.Query(q, conversationID, before.Format(time.RFC3339), limit)
	} else {
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url, m.reply_to_message_id, m.forwarded_from_message_id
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

	var res []Message // the list of messages to return
	
	for rows.Next() {
		var id string
		var conv string
		var senderID sql.NullInt64
		var senderName sql.NullString
		var sentAt sql.NullString
		var text sql.NullString
		var media sql.NullString
		var replyTo sql.NullString
		var forwardedFrom sql.NullString
		if err := rows.Scan(&id, &conv, &senderID, &senderName, &sentAt, &text, &media, &replyTo, &forwardedFrom); err != nil {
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

		// check if add the replyTo field and forwardedFrom field
		if replyTo.Valid && replyTo.String != "" {
			m.ReplyTo = replyTo.String
		}
		if forwardedFrom.Valid && forwardedFrom.String != "" {
			m.ForwardedFrom = forwardedFrom.String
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

// CreateMessage inserts a new text message in the given conversation if the sender is a member.
func (db *appdbimpl) CreateMessage(conversationID string, senderID int, text string, replyToMessageID string) (Message, error) {
	// basic validation
	if conversationID == "" || text == "" {
		return Message{}, fmt.Errorf("invalid empty fields")
	}

	// check if there is a conversation membership
	// only conversation's members can send messages in that conversation
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, senderID).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows { // no records found
			return Message{}, sql.ErrNoRows
		}
		return Message{}, err
	}

	// generate message id according to the pattern
	now := time.Now().UTC()
	msgID := fmt.Sprintf("m_%d", now.UnixNano())

	// insert message into the db, with eventual reply_to_message_id
	_, err = db.c.Exec(`INSERT INTO messages(id, conversation_id, sender_id, text, sent_at, reply_to_message_id) VALUES(?,?,?,?,?,?)`,
		msgID, conversationID, senderID, text, now.Format(time.RFC3339), sql.NullString{String: replyToMessageID, Valid: replyToMessageID != ""})
	if err != nil {
		return Message{}, err
	}

	// update conversation snippet & timestamp
	_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = ?, last_snippet = ? WHERE id = ?`, now.Format(time.RFC3339), text, conversationID)

	// build response model after recovering sender name
	var senderName sql.NullString
	_ = db.c.QueryRow("SELECT name FROM users WHERE id = ?", senderID).Scan(&senderName)

	m := Message{
		MessageId:      msgID,
		ConversationId: conversationID,
		SenderId:       fmt.Sprintf("u_%d", senderID),
		SenderName:     senderName.String,
		SentAt:         now,
		Kind:           "text",
		Text:           text,
		Status:         "delivered",
		Reactions:      []Reaction{},
	}
	if replyToMessageID != "" {
		m.ReplyTo = replyToMessageID
	}
	return m, nil
}

// CreateMediaMessage inserts a new media message in the given conversation if the sender is a member.
func (db *appdbimpl) CreateMediaMessage(conversationID string, senderID int, mediaURL string, kind string, replyToMessageID string) (Message, error) {
	// basic validation
	if conversationID == "" || mediaURL == "" {
		return Message{}, fmt.Errorf("invalid empty fields")
	}

	// validate kind (photo or gif)
	if kind != "photo" && kind != "gif" {
		kind = "photo" 
	}

	// check if there is a conversation membership
	// only conversation's members can send messages in that conversation
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, senderID).Scan(&exists)
	if err != nil {
		if err == sql.ErrNoRows {
			return Message{}, sql.ErrNoRows
		}
		return Message{}, err
	}

	now := time.Now().UTC()
	msgID := fmt.Sprintf("m_%d", now.UnixNano())

	// insert media message into db (no text, only media_url) with eventual reply_to_message_id
	_, err = db.c.Exec(`INSERT INTO messages(id, conversation_id, sender_id, media_url, sent_at, reply_to_message_id) VALUES(?,?,?,?,?,?)`,
		msgID, conversationID, senderID, mediaURL, now.Format(time.RFC3339), sql.NullString{String: replyToMessageID, Valid: replyToMessageID != ""})
	if err != nil {
		return Message{}, err
	}

	// update conversation snippet & timestamp
	_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = ?, last_snippet = ? WHERE id = ?`, now.Format(time.RFC3339), "[media]", conversationID)

	// build response
	var senderName sql.NullString
	_ = db.c.QueryRow("SELECT name FROM users WHERE id = ?", senderID).Scan(&senderName)

	m := Message{
		MessageId:      msgID,
		ConversationId: conversationID,
		SenderId:       fmt.Sprintf("u_%d", senderID),
		SenderName:     senderName.String,
		SentAt:         now,
		Kind:           kind,
		MediaUrl:       mediaURL,
		Status:         "delivered",
		Reactions:      []Reaction{},
	}
	if replyToMessageID != "" {
		m.ReplyTo = replyToMessageID
	}
	return m, nil
}
