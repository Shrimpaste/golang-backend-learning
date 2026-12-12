package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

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
			(4, 104, '2026-12-11', 'booked');
	`)
	if err != nil {
		log.Fatal(err)
	}

	return db
}

// 查询指定日期的剩余预约名额
func remainingSlots(
	db *sql.DB,
	date string,
	capacity int,
) (int, error) {
	var count int

	/* BUG: 查询结果与实际占用名额不符
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM appointments
		WHERE appointment_date = ?
	`, date).Scan(&count)
	*/
	// 修复后的查询语句，确保只计算状态为 'booked' 的预约
	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM appointments
		WHERE appointment_date = ? AND status = 'booked'
	`, date).Scan(&count)
	if err != nil {
		return 0, err
	}

	return capacity - count, nil
}

func main() {
	db := initDB()
	defer db.Close()

	dates := []string{
		"2026-12-10",
		"2026-12-11",
		"2026-12-12",
	}

	for _, date := range dates {
		n, err := remainingSlots(db, date, 5)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("%s: %d\n", date, n)
	}
}
