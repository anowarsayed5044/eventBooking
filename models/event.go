package models

import (
	"database/sql"
	"eventBooking/db"
	"time"
)

type Event struct {
	ID          int
	Name        string `binding:"required"`
	Description string `binding:"required"`
	Location    string `binding:"required"`
	DateTime    time.Time
	UserId      int
}

var events []Event

func (e Event) Save() error {
	query := "INSERT INTO events (name, description, location, date_time, user_id) VALUES (?, ?, ?, ?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			panic(err)
		}
	}(stmt)

	// Format DateTime as a string to match the DB's TEXT storage (e.g., SQLite)
	exec, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime.Format(time.RFC3339), e.UserId)
	if err != nil {
		return err
	}
	id, err := exec.LastInsertId()
	if err != nil {
		return err
	}
	e.ID = int(id)
	events = append(events, e)
	return nil
}

func GetAllEvents() ([]Event, error) {
	// Explicitly list columns to avoid relying on SELECT * order
	query := "SELECT id, name, description, location, date_time, user_id FROM events"
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			panic(err)
		}
	}(rows)

	// Reset the in-memory slice to avoid duplicates across calls
	events = nil

	for rows.Next() {
		var event Event
		var dateStr string
		err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &dateStr, &event.UserId)
		if err != nil {
			return nil, err
		}

		// Parse the date string into time.Time (try common formats)
		t, parseErr := time.Parse(time.RFC3339, dateStr)
		if parseErr != nil {
			// Fallback to a common SQLite datetime format "YYYY-MM-DD HH:MM:SS"
			t, parseErr = time.Parse("2006-01-02 15:04:05", dateStr)
			if parseErr != nil {
				return nil, parseErr
			}
		}
		event.DateTime = t

		events = append(events, event)
	}

	return events, nil
}

func GetEventById(id int) (Event, error) {
	query := "SELECT id, name, description, location, date_time, user_id FROM events WHERE id = ?"
	row := db.DB.QueryRow(query, id)
	var event Event
	var dateStr string
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &dateStr, &event.UserId)
	if err != nil {
		return event, err
	}
	t, parseErr := time.Parse(time.RFC3339, dateStr)
	if parseErr != nil {
		return event, parseErr
	}
	event.DateTime = t
	return event, nil
}

func (e Event) Update() error {
	query := `UPDATE events SET name = ?, description = ?, location = ?, date_time = ? WHERE id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			panic(err)
		}
	}(stmt)
	e.UserId = 1
	e.DateTime = time.Now()

	_, err = stmt.Exec(e.Name, e.Description, e.Location, e.DateTime.Format(time.RFC3339), e.ID)
	if err != nil {
		return err
	}
	return nil
}

func (e Event) Delete() error {
	query := "DELETE FROM events WHERE id = ?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			return
		}
	}(stmt)
	_, err = stmt.Exec(e.ID)
	if err != nil {
		return err
	}
	return nil
}

func (e Event) Register(userId int) error {
	query := `INSERT INTO registrations (id, user_id) VALUES (?, ?)`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			return
		}
	}(stmt)
	_, err = stmt.Exec(e.ID, userId)
	if err != nil {
		return err
	}
	return nil
}

func (e Event) CancelRegistration(userId int) error {
	query := `DELETE FROM registrations WHERE event_id = ? AND user_id = ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer func(stmt *sql.Stmt) {
		err := stmt.Close()
		if err != nil {
			return
		}
	}(stmt)
	_, err = stmt.Exec(e.ID, userId)
	if err != nil {
		return err
	}
	return nil
}
