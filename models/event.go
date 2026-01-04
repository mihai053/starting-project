package models

import (
	"time"

	"example.com/rest-api/db"
)

type Event struct {
	ID int64
	Name string `binding:"required"`
	Description string `binding:"required"`
	Location string `binding:"required"`
	DateTime time.Time
	UserID int64
}

func (e *Event) Save() error {
	// later: add it to a database

	query := `
	INSERT INTO events(name, description, location, date_time, user_id)
	VALUES (?, ?, ?, ?, ?)
	` // pregateste query-ul fara date in sine
	stmt, err := db.DB.Prepare(query) // pregatim si returneaza un statement
	// prepare este tinut in memorie
	if err != nil {
		return err
	}

	defer stmt.Close() // inchiderea statementului

	result, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserID) // injectam datele, dar fara sql injection

	if err != nil {
		return err
	}

	id, err := result.LastInsertId() // pentru a prelua ultimul id din tabel
	e.ID = id


	return err
}

func GetAllEvents() ([]Event, error) {
	query := "SELECT * FROM events"
	rows, err := db.DB.Query(query) // este direct executat (exec este pentru update/insert, iar query este pentru a prelua date)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var events []Event

	for rows.Next() {
		var event Event 
		err := rows.Scan(&event.ID, &event.Name, &event.Description, &event.Location ,&event.DateTime, &event.UserID)

		if err!= nil {
			return nil, err
		}

		events = append(events, event)
	}

	return events, nil
}

func GetEventById(id int64) (*Event, error) {
	query := "SELECT * FROM events WHERE id = ?"

	row := db.DB.QueryRow(query, id)

	var event Event
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.DateTime, &event.UserID)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (e Event) Update() error {
	query := `
	UPDATE events
	SET name = ?, description = ?, location = ?, date_time = ? 
	WHERE id = ?
	`
	stmt, err := db.DB.Prepare(query) 

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.ID)

	return err
}

func (event Event) Delete() error {
	query := `DELETE FROM events WHERE id = ?`

	stmt, err := db.DB.Prepare(query) 
	
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(event.ID)

	return err
}

func (event Event) Register(userId int64) error {
	query := "INSERT INTO registrations(event_id, user_id) VALUES (?, ?)"
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

    _, err = stmt.Exec(event.ID, userId)

	return err
}

func (event Event) CancelRegistration(userId int64) error {
	query := "DELETE FROM registrations WHERE event_id = ? AND user_id = ?"
    stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

    _, err = stmt.Exec(event.ID, userId)

	return err
}

