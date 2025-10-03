package models

import (
	"database/sql"
	"eventBooking/db"
	"eventBooking/utils"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := `INSERT INTO users (email, password) VALUES ($1, $2)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(stmt)
	passwordHash, err := utils.HashPassword(u.Password)
	if err != nil {
		return err
	}
	result, err := stmt.Exec(u.Email, passwordHash)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	u.ID = int(id)
	return err
}

func (u User) ValidateCredentials(email string) (int, error) {
	query := `SELECT id, password FROM users WHERE email = $1`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return 0, err
	}
	result := stmt.QueryRow(email)
	var hashedPassword string
	err = result.Scan(&u.ID, &hashedPassword)
	if err != nil {
		return 0, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(u.Password))
	if err != nil {
		return 0, err
	}
	return u.ID, nil
}
