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

	SetUserName(id int, name string) error                                              // method for updating the username
	GetUser(id int) (User, error)                                                       // method for recovering the User object
	ExistsUserByName(name string) (bool, error)                                         // checks if a username is already in use
	GetUserIDByName(name string) (int, error)                                           // returns the id for a username
	SetUserPhotoURL(id int, url string) error                                           // set photo_url for a user
	SearchUsers(q string, limit int) ([]User, error)                                    // search users by name (case-insensitive, also with a substring)
	ListConversations(userID int, limit int, offset int) ([]ConversationSummary, error) // list of conversations for a user
	ListMessages(conversationID string, userID int, limit int, before *time.Time) ([]Message, error)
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

	// Ensure the "users" table exists; CREATE TABLE IF NOT EXISTS is safe to run multiple times.
	// Add photo_url column to store profile images.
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

	// Ensure the photo_url column exists for migrations from older schema versions.
	_, _ = db.Exec("ALTER TABLE users ADD COLUMN photo_url TEXT;")

	// Conversations and messages schema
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

	// Conversation members schema
	sqlMembers := `
	CREATE TABLE IF NOT EXISTS conversation_members (
		conversation_id TEXT,
		user_id INTEGER
	);`
	_, _ = db.Exec(sqlMembers)

	// Messages schema
	sqlMsgs := `
	CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		conversation_id TEXT,
		sender_id INTEGER,
		text TEXT,
		media_url TEXT,
		sent_at DATETIME
	);`
	_, _ = db.Exec(sqlMsgs)

	return &appdbimpl{
		c: db,
	}, nil
}

func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}
