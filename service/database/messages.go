package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// message kinds used across message operations
	MessageKindPhoto    = "photo"
	MessageKindText     = "text"
	MessageSnippetMedia = "[media]"
)

// ListMessages returns the messages for a conversation if the given user is a member.
// Results are ordered from newest to oldest. If 'before' is provided, only messages
// with sent_at < before are returned.
func (db *appdbimpl) ListMessages(conversationID string, userID int, limit int, before *time.Time) ([]Message, error) {
	// check if user is a member of the conversation
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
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
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url, m.reply_to_message_id, m.forwarded_from_message_id, m.read_at
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND m.sent_at < ?
		ORDER BY m.sent_at DESC
		LIMIT ?`
		rows, err = db.c.Query(q, conversationID, before.Format(time.RFC3339), limit)
	} else {
		q = `SELECT m.id, m.conversation_id, m.sender_id, u.name, m.sent_at, m.text, m.media_url, m.reply_to_message_id, m.forwarded_from_message_id, m.read_at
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
	defer func() { _ = rows.Close() }()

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
		var readAt sql.NullString
		if err := rows.Scan(&id, &conv, &senderID, &senderName, &sentAt, &text, &media, &replyTo, &forwardedFrom, &readAt); err != nil {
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
			m.Kind = MessageKindPhoto
		} else {
			m.Kind = MessageKindText
		}

		// check if add the replyTo field and forwardedFrom field
		if replyTo.Valid && replyTo.String != "" {
			m.ReplyTo = replyTo.String
		}
		if forwardedFrom.Valid && forwardedFrom.String != "" {
			m.ForwardedFrom = forwardedFrom.String
		}

		// set status based on read_at
		if readAt.Valid && readAt.String != "" {
			m.Status = "read"
		} else {
			m.Status = "delivered"
		}

		// load reactions for this message
		reactRows, err := db.c.Query(`
			SELECT r.id, r.user_id, u.name, r.emoji, r.created_at
			FROM reactions r
			LEFT JOIN users u ON u.id = r.user_id
			WHERE r.message_id = ?
			ORDER BY r.created_at ASC`, id)
		if err != nil {
			return nil, err
		}
		m.Reactions = []Reaction{}
		for reactRows.Next() {
			var rid string
			var ruid sql.NullInt64
			var runame sql.NullString
			var remoji sql.NullString
			var rcreated sql.NullString
			if err := reactRows.Scan(&rid, &ruid, &runame, &remoji, &rcreated); err != nil {
				return nil, err
			}
			r := Reaction{ReactionId: rid, MessageId: id}
			if ruid.Valid {
				r.UserId = fmt.Sprintf("u_%d", ruid.Int64)
			}
			if runame.Valid {
				r.UserName = runame.String
			}
			if remoji.Valid {
				r.Emoji = remoji.String
			}
			if rcreated.Valid {
				if t, err := time.Parse(time.RFC3339, rcreated.String); err == nil {
					r.CreatedAt = t
				}
			}
			m.Reactions = append(m.Reactions, r)
		}
		if err := reactRows.Err(); err != nil {
			return nil, err
		}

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
		if errors.Is(err, sql.ErrNoRows) { // no records found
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

// CreateMediaMessage inserts a new media message (optionally with a caption) in the given conversation if the sender is a member.
func (db *appdbimpl) CreateMediaMessage(conversationID string, senderID int, mediaURL string, kind string, caption string, replyToMessageID string) (Message, error) {
	// basic validation
	if conversationID == "" || mediaURL == "" {
		return Message{}, fmt.Errorf("invalid empty fields")
	}

	// validate kind (photo or gif)
	if kind != MessageKindPhoto && kind != "gif" {
		kind = MessageKindPhoto
	}

	// check if there is a conversation membership
	// only conversation's members can send messages in that conversation
	var exists int
	err := db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, senderID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, sql.ErrNoRows
		}
		return Message{}, err
	}

	now := time.Now().UTC()
	msgID := fmt.Sprintf("m_%d", now.UnixNano())

	// insert media message into db with optional caption text and media_url, plus eventual reply_to_message_id
	_, err = db.c.Exec(`INSERT INTO messages(id, conversation_id, sender_id, text, media_url, sent_at, reply_to_message_id) VALUES(?,?,?,?,?,?,?)`,
		msgID, conversationID, senderID, caption, mediaURL, now.Format(time.RFC3339), sql.NullString{String: replyToMessageID, Valid: replyToMessageID != ""})
	if err != nil {
		return Message{}, err
	}

	// update conversation snippet & timestamp (use caption if provided, otherwise fallback)
	snippet := MessageSnippetMedia
	if strings.TrimSpace(caption) != "" {
		snippet = caption
	}
	_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = ?, last_snippet = ? WHERE id = ?`, now.Format(time.RFC3339), snippet, conversationID)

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
		Text:           caption,
		MediaUrl:       mediaURL,
		Status:         "delivered",
		Reactions:      []Reaction{},
	}
	if replyToMessageID != "" {
		m.ReplyTo = replyToMessageID
	}
	return m, nil
}

// ForwardMessage forwards an existing message to a target conversation.
func (db *appdbimpl) ForwardMessage(originalMessageID string, targetConversationID string, forwarderUserID int) (Message, error) {
	// get the original message details
	var origConvID string
	var origText sql.NullString
	var origMediaURL sql.NullString
	err := db.c.QueryRow(`SELECT conversation_id, text, media_url FROM messages WHERE id = ?`, originalMessageID).
		Scan(&origConvID, &origText, &origMediaURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, sql.ErrNoRows // message not found
		}
		return Message{}, err
	}

	// verify the forwarder has access to the message
	var exists int
	err = db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", origConvID, forwarderUserID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, sql.ErrNoRows // no access to original message
		}
		return Message{}, err
	}

	// verify the forwarder is a member of the target conversation
	err = db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", targetConversationID, forwarderUserID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, sql.ErrNoRows // not a member of target conversation
		}
		return Message{}, err
	}

	// create new message in target conversation
	now := time.Now().UTC()
	newMsgID := fmt.Sprintf("m_%d", now.UnixNano())

	// determine the kind of message (text or media)
	var kind string
	var snippet string
	switch {
	case origMediaURL.Valid && origMediaURL.String != "":
		// media message
		kind = MessageKindPhoto // default to photo for forwarded media
		snippet = MessageSnippetMedia
		_, err = db.c.Exec(`INSERT INTO messages(id, conversation_id, sender_id, media_url, sent_at, forwarded_from_message_id) VALUES(?,?,?,?,?,?)`,
			newMsgID, targetConversationID, forwarderUserID, origMediaURL.String, now.Format(time.RFC3339), originalMessageID)
	case origText.Valid && origText.String != "":
		// text message
		kind = MessageKindText
		snippet = origText.String
		_, err = db.c.Exec(`INSERT INTO messages(id, conversation_id, sender_id, text, sent_at, forwarded_from_message_id) VALUES(?,?,?,?,?,?)`,
			newMsgID, targetConversationID, forwarderUserID, origText.String, now.Format(time.RFC3339), originalMessageID)
	default:
		return Message{}, fmt.Errorf("original message has no content")
	}

	if err != nil {
		return Message{}, err
	}

	// update target conversation snippet & timestamp
	_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = ?, last_snippet = ? WHERE id = ?`, now.Format(time.RFC3339), snippet, targetConversationID)

	// build response
	var forwarderName sql.NullString
	_ = db.c.QueryRow("SELECT name FROM users WHERE id = ?", forwarderUserID).Scan(&forwarderName)

	m := Message{
		MessageId:      newMsgID,
		ConversationId: targetConversationID,
		SenderId:       fmt.Sprintf("u_%d", forwarderUserID),
		SenderName:     forwarderName.String,
		SentAt:         now,
		Kind:           kind,
		Status:         "delivered",
		Reactions:      []Reaction{},
		ForwardedFrom:  originalMessageID,
	}

	if kind == MessageKindText && origText.Valid {
		m.Text = origText.String
	} else if kind == MessageKindPhoto && origMediaURL.Valid {
		m.MediaUrl = origMediaURL.String
	}

	// return the forwarded message
	return m, nil
}

// AddReaction adds a reaction (emoji) to a message if the user has access to it.
func (db *appdbimpl) AddReaction(messageID string, userID int, emoji string) (Reaction, error) {
	// get the message's conversation_id to verify access
	var conversationID string
	err := db.c.QueryRow(`SELECT conversation_id FROM messages WHERE id = ?`, messageID).Scan(&conversationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Reaction{}, sql.ErrNoRows // message not found
		}
		return Reaction{}, err
	}

	// verify user is a member of the conversation (has access to the message)
	var exists int
	err = db.c.QueryRow("SELECT 1 FROM conversation_members WHERE conversation_id = ? AND user_id = ? LIMIT 1", conversationID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Reaction{}, sql.ErrNoRows // no access to the message
		}
		return Reaction{}, err
	}

	// create the reaction
	now := time.Now().UTC()
	reactionID := fmt.Sprintf("r_%d", now.UnixNano())

	_, err = db.c.Exec(`INSERT INTO reactions(id, message_id, user_id, emoji, created_at) VALUES(?,?,?,?,?)`,
		reactionID, messageID, userID, emoji, now.Format(time.RFC3339))
	if err != nil {
		return Reaction{}, err
	}

	// get user name for the response
	var userName sql.NullString
	_ = db.c.QueryRow("SELECT name FROM users WHERE id = ?", userID).Scan(&userName)

	// build response
	r := Reaction{
		ReactionId: reactionID,
		MessageId:  messageID,
		UserId:     fmt.Sprintf("u_%d", userID),
		UserName:   userName.String,
		Emoji:      emoji,
		CreatedAt:  now,
	}

	return r, nil
}

func (db *appdbimpl) RemoveReaction(messageID string, reactionID string, userID int) error {
	// verify that the message is owned by a conversation that the user has access to
	var conversationID string
	err := db.c.QueryRow(`
		SELECT m.conversation_id
		FROM messages m
		JOIN conversation_members cm ON cm.conversation_id = m.conversation_id
		WHERE m.id = ? AND cm.user_id = ?
		LIMIT 1
		`, messageID, userID).Scan(&conversationID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows // message not found or no access to the conversation
		}
		return err
	}

	// verify that the reaction exists and is owned by the user
	var exists int
	err = db.c.QueryRow("SELECT 1 FROM reactions WHERE id = ? AND message_id = ? AND user_id = ? LIMIT 1", reactionID, messageID, userID).Scan(&exists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows // reaction not found or not owned by user
		}
		return err
	}

	// delete the reaction
	_, err = db.c.Exec("DELETE FROM reactions WHERE id = ? AND message_id = ? AND user_id = ?", reactionID, messageID, userID)
	if err != nil {
		return err
	}

	return nil
}

// DeleteMessage removes a message if it was sent by the specified user.
func (db *appdbimpl) DeleteMessage(messageID string, userID int) error {
	// verify ownership and fetch conversation id
	var convID string
	err := db.c.QueryRow("SELECT conversation_id FROM messages WHERE id = ? AND sender_id = ? LIMIT 1", messageID, userID).Scan(&convID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sql.ErrNoRows
		}
		return err
	}
	// cleanup reactions first
	if _, err := db.c.Exec("DELETE FROM reactions WHERE message_id = ?", messageID); err != nil {
		return err
	}
	// delete message
	if _, err := db.c.Exec("DELETE FROM messages WHERE id = ?", messageID); err != nil {
		return err
	}

	// recompute last snippet/timestamp for the conversation
	var lastText sql.NullString
	var lastMedia sql.NullString
	var lastAt sql.NullString
	_ = db.c.QueryRow(`SELECT text, media_url, sent_at FROM messages WHERE conversation_id = ? ORDER BY sent_at DESC LIMIT 1`, convID).
		Scan(&lastText, &lastMedia, &lastAt)

	if lastAt.Valid {
		// there is still at least one message
		snippet := ""
		if lastText.Valid && lastText.String != "" {
			snippet = lastText.String
		} else if lastMedia.Valid && lastMedia.String != "" {
			snippet = "[media]"
		}
		_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = ?, last_snippet = ? WHERE id = ?`, lastAt.String, snippet, convID)
	} else {
		// no messages left, clear metadata
		_, _ = db.c.Exec(`UPDATE conversations SET last_message_at = NULL, last_snippet = '' WHERE id = ?`, convID)
	}
	return nil
}

// MarkConversationMessagesAsRead marks all unread messages in a conversation as read for a given user.
func (db *appdbimpl) MarkConversationMessagesAsRead(conversationID string, userID int) error {
	_, err := db.c.Exec(`
		UPDATE messages
		SET read_at = datetime('now')
		WHERE conversation_id = ? AND sender_id != ? AND read_at IS NULL
	`, conversationID, userID)
	return err
}
