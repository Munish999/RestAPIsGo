package models

import (
	"errors"
	"rest/api-app/db"
	"rest/api-app/utils"
)

type User struct {
	ID       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := "INSERT INTO users(email, password) VALUES (?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	u.Password, _ = utils.HashPassword(u.Password)
	res, err := stmt.Exec(u.Email, u.Password)
	if err != nil {
		return err
	}
	uId, err := res.LastInsertId()
	if err != nil {
		return err
	}
	u.ID = uId
	return err
}

func (u *User) ValidateUsersCred() error {
	query := "Select id, email, password FROM users Where email=?"
	row := db.DB.QueryRow(query, u.Email)
	var retrievedPass string
	err := row.Scan(&u.ID, &u.Email, &retrievedPass)
	if err != nil {
		return errors.New("credentials invalid")
	}
	passValid := utils.CheckPasswordHash(u.Password, retrievedPass)
	if !passValid {
		return errors.New("invalid user details")
	}
	return nil
}
