package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

type Appointment struct {
	ID        int
	PatientID int
	Date      string
	Status    string
}

var ErrAppointmentNotFound = errors.New("no active appointment found")

func initDB() *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		log.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE appointments (
			id INTEGER PRIMARY KEY,
			patient_id INTEGER NOT NULL,
			appointment_date TEXT NOT NULL,
			status TEXT NOT NULL
		);

		INSERT INTO appointments VALUES
			(1, 101, '2026-12-10', 'booked'),
			(2, 102, '2026-12-10', 'booked'),
			(3, 103, '2026-12-10', 'cancelled'),
			(4, 104, '2026-12-11', 'booked'),
			(5, 101, '2026-12-15', 'booked'),
			(6, 101, '2026-12-20', 'cancelled');
	`)
	if err != nil {
		db.Close()
		log.Fatal(err)
	}

	return db
}

// 只在该患者状态为 booked 的记录里，按预约日期找最新一条。
func findLatestAppointment(db *sql.DB, patientID int) (Appointment, error) {
	var a Appointment
	err := db.QueryRow(`
		SELECT id, patient_id, appointment_date, status
		FROM appointments
		WHERE patient_id = ? AND status = 'booked'
		ORDER BY appointment_date DESC, id DESC
		LIMIT 1
	`, patientID).Scan(&a.ID, &a.PatientID, &a.Date, &a.Status)

	if errors.Is(err, sql.ErrNoRows) {
		return Appointment{}, ErrAppointmentNotFound
	}
	if err != nil {
		return Appointment{}, err
	}

	return a, nil
}

func main() {
	db := initDB()
	defer db.Close()

	for _, id := range []int{101, 102, 103, 999} {
		a, err := findLatestAppointment(db, id)
		if errors.Is(err, ErrAppointmentNotFound) {
			fmt.Printf("患者 %d: %v\n", id, err)
			continue
		}
		if err != nil {
			log.Fatalf("查询患者 %d 的预约: %v", id, err)
		}
		fmt.Printf("患者 %d: %+v\n", id, a)
	}
}
