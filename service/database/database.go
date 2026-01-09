/*
Package database is the middleware between the app database and the code. All data (de)serialization (save/load) from a
persistent database are handled here. Database specific logic should never escape this package.

To use this package you need to apply migrations to the database if needed/wanted, connect to it (using the database
data source name from config), and then initialize an instance of AppDatabase from the DB connection.

For example, this code adds a parameter in `webapi` executable for the database data source name (add it to the
main.WebAPIConfiguration structure):

	DB struct {
		Filename string `conf:""`
	}

This is an example on how to migrate the DB and connect to it:

	// Start Database
	logger.Println("initializing database support")
	db, err := sql.Open("sqlite3", "./foo.db")
	if err != nil {
		logger.WithError(err).Error("error opening SQLite DB")
		return fmt.Errorf("opening SQLite: %w", err)
	}
	defer func() {
		logger.Debug("database stopping")
		_ = db.Close()
	}()

Then you can initialize the AppDatabase and pass it to the api package.
*/
package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// AppDatabase is the high level interface for the DB
type AppDatabase interface {
	GetName() (string, error)
	SetName(name string) error
	Ping() error

	Login(username string) (int, error) // method for the login

	// Users management
	SetUserName(id int, name string) error                                 // method to set username
	GetUser(id int) (User, error)                                          // method to get a user by id
	ExistsUserByName(name string) (bool, error)                            // method to check if a username is already in use
	GetUserIDByName(name string) (int, error)                              // returns the id for a username
	SetUserPhotoURL(id int, url string) error                              // set photo_url for a user
	SetGroupPhotoURL(conversationID string, actorID int, url string) error // set photo_url for a group conversation
	SearchUsers(q string, limit int) ([]User, error)                       // search users by name (case-insensitive, also with a substring)

	// Conversation management
	CreateDirectConversation(userID1 int, userID2 int) (string, error)                        // create a direct conversation between two users
	CreateGroupConversation(creatorID int, groupName string, memberIDs []int) (string, error) // create a group conversation
	ListConversations(userID int, limit int, offset int) ([]ConversationSummary, error)       // list of conversations for a user
	GetConversationSummary(conversationID string, userID int) (ConversationSummary, error)    // get a single conversation summary
	AddMembersToGroup(conversationID string, actorID int, usernames []string) error           // add one or more users to a group
	LeaveGroup(conversationID string, userID int) error                                       // leave a group conversation
	SetGroupName(conversationID string, actorID int, name string) error                       // set/rename group conversation title
	GetGroup(conversationID string, actorID int) (Group, error)                               // get group details for a conversation
	ClearConversationPreview(conversationID string) error                                     // clear last_message_at/snippet for an empty conversation

	// Message management
	ListMessages(conversationID string, userID int, limit int, before *time.Time) ([]Message, error)                                                // list of messages in a conversation
	CreateMessage(conversationID string, senderID int, text string, replyToMessageID string) (Message, error)                                       // create a text message in a conversation
	CreateMediaMessage(conversationID string, senderID int, mediaURL string, kind string, caption string, replyToMessageID string) (Message, error) // create a media message in a conversation
	ForwardMessage(originalMessageID string, targetConversationID string, forwarderUserID int) (Message, error)                                     // forward a message to another conversation
	DeleteMessage(messageID string, userID int) error                                                                                               // delete a message if owned by user
	MarkConversationMessagesAsRead(conversationID string, userID int) error                                                                         // mark all unread messages in a conversation as read for a user

	// Reaction management
	AddReaction(messageID string, userID int, emoji string) (Reaction, error) // add a reaction to a message
	RemoveReaction(messageID string, reactionID string, userID int) error     // remove a reaction from a message
}

type appdbimpl struct {
	c *sql.DB
}

// New returns a new instance of AppDatabase based on the SQLite connection `db`.
// `db` is required - an error will be returned if `db` is `nil`.
func New(db *sql.DB) (AppDatabase, error) {
	if db == nil {
		return nil, errors.New("database is required when building a AppDatabase")
	}

	// ensure the "users" table exists
	sqlStmt := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		photo_url TEXT
	);`

	_, err := db.Exec(sqlStmt)
	if err != nil {
		return nil, fmt.Errorf("error creating database structure: %w", err)
	}

	// ensure the photo_url column exists
	_, _ = db.Exec("ALTER TABLE users ADD COLUMN photo_url TEXT;")

	// ensure the "conversations" and "messages" tables exist
	sqlConv := `
	CREATE TABLE IF NOT EXISTS conversations (
		id TEXT PRIMARY KEY,
		kind TEXT,
		title TEXT,
		photo_url TEXT,
		last_message_at DATETIME,
		last_snippet TEXT
	);`
	_, _ = db.Exec(sqlConv)

	// conversation members schema
	sqlMembers := `
	CREATE TABLE IF NOT EXISTS conversation_members (
		conversation_id TEXT,
		user_id INTEGER
	);`
	_, _ = db.Exec(sqlMembers)

	// messages schema
	sqlMsgs := `
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		conversation_id TEXT,
		sender_id INTEGER,
		text TEXT,
		media_url TEXT,
		sent_at DATETIME,
		reply_to_message_id TEXT,
		forwarded_from_message_id TEXT
	);`
	_, _ = db.Exec(sqlMsgs)

	// add new columns if they don't exist (not required fields)
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN reply_to_message_id TEXT;")
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN forwarded_from_message_id TEXT;")
	_, _ = db.Exec("ALTER TABLE messages ADD COLUMN read_at DATETIME;")

	// reactions schema
	sqlReactions := `
	CREATE TABLE IF NOT EXISTS reactions (
		id TEXT PRIMARY KEY,
		message_id TEXT,
		user_id INTEGER,
		emoji TEXT,
		created_at DATETIME
	);`
	_, _ = db.Exec(sqlReactions)

	return &appdbimpl{
		c: db,
	}, nil
}

func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}
