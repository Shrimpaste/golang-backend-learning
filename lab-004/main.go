package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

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

func latestAppointmentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		patientID, err := strconv.Atoi(r.URL.Query().Get("patient_id"))
		if err != nil || patientID <= 0 {
			http.Error(w, "invalid patient_id", http.StatusBadRequest)
			return
		}

		a, err := findLatestAppointment(db, patientID)
		if errors.Is(err, ErrAppointmentNotFound) {
			http.Error(w, "no active appointment found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "query failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(a); err != nil {
			log.Printf("encode appointment: %v", err)
		}
	}
}

func main() {
	db := initDB()
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /appointments/latest", latestAppointmentHandler(db))
	log.Println("Server running at http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
