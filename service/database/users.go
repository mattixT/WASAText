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

	// if there is the photo, it is assigned to the Url
	if photoUrl.Valid {
		u.PhotoUrl = photoUrl.String
	}

	return u, nil
}

// ExistsUserByName returns true if a user with the provided name exists in the DB
func (db *appdbimpl) ExistsUserByName(name string) (bool, error) {
	var id int
	err := db.c.QueryRow("SELECT id FROM users WHERE name = ?", name).Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// GetUserIDByName returns the internal integer id for a given username
func (db *appdbimpl) GetUserIDByName(name string) (int, error) {
	var id int
	err := db.c.QueryRow("SELECT id FROM users WHERE name = ?", name).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (db *appdbimpl) GetUserById(id int) (User, error) {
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

	// if there is the photo, it is assigned to the Url
	if photoUrl.Valid {
		u.PhotoUrl = photoUrl.String
	}

	return u, nil
}

// SetUserPhotoURL updates the photo_url field for the given user id
func (db *appdbimpl) SetUserPhotoURL(id int, url string) error {
	_, err := db.c.Exec("UPDATE users SET photo_url = ? WHERE id = ?", url, id)
	return err
}

// SearchUsers returns a list of users whose name contains q substring (case-insensitive).
func (db *appdbimpl) SearchUsers(q string, limit int) ([]User, error) {
	// check limit in the number of results
	if limit <= 0 {
		limit = 0
	}
	if limit > 150 {
		limit = 150
	}

	// use LIKE for substring match
	pattern := "%" + q + "%"
	rows, err := db.c.Query("SELECT id, name, photo_url FROM users WHERE name LIKE ? LIMIT ?", pattern, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var res []User    // array of users resulting after the research
	for rows.Next() { // iterate over the result of the query
		var id int
		var name string
		var photo sql.NullString
		if err := rows.Scan(&id, &name, &photo); err != nil {
			return nil, err
		}
		u := User{
			UserId: fmt.Sprintf("u_%d", id),
			Name:   name,
		}
		if photo.Valid {
			u.PhotoUrl = photo.String
		}
		res = append(res, u) // add the user to the array of users that is beaing composed
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil // return the array of users
}
