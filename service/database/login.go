package database

import (
	"database/sql"
	"errors"
	"fmt"
)

// Login searches the user. If it doesn't exist, it will be created. The id is returned.
func (db *appdbimpl) Login(username string) (int, error) {
	var id int
	// control if the user already exists
	err := db.c.QueryRow("SELECT id FROM users WHERE name = ?", username).Scan(&id)

	if errors.Is(err, sql.ErrNoRows) {
		// if the user does not exist
		res, err := db.c.Exec("INSERT INTO users (name) VALUES (?)", username)
		if err != nil {
			return 0, fmt.Errorf("errore creazione utente: %w", err)
		}

		lastID, err := res.LastInsertId()
		if err != nil {
			return 0, err
		}
		return int(lastID), nil

	} else if err != nil {
		// generic error
		return 0, err
	}

	// id is returned
	return id, nil
}
