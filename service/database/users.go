package database

import (
	"database/sql"
	"fmt"
)

func (db *appdbimpl) SetUserName(id int, name string) error {
	_, err := db.c.Exec("UPDATE users SET name = ? WHERE id = ?", name, id)
	return err
}

func (db *appdbimpl) GetUser(id int) (User, error) {
	var u User

	u.UserId = fmt.Sprintf("u_%d", id)

	// to manage the possible null value for the photo
	var photoUrl sql.NullString

	// take "name" and "photoUrl" from the query
	query := "SELECT name, photo_url FROM users WHERE id = ?"
	err := db.c.QueryRow(query, id).Scan(&u.Name, &photoUrl)

	if err != nil {
		return u, err
	}

	// If there is the photo, it is assigned to the Url
	if photoUrl.Valid {
		u.PhotoUrl = photoUrl.String
	}

	return u, nil
}
