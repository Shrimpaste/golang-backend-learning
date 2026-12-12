package main

import "testing"

func TestRemainingSlots(t *testing.T) {
	db := initDB()
	defer db.Close()

	cases := []struct {
		date string
		want int
	}{
		{"2026-12-10", 3},
		{"2026-12-11", 4},
		{"2026-12-12", 5},
	}

	for _, c := range cases {
		got, err := remainingSlots(db, c.date, 5)

		if err != nil {
			t.Fatal(err)
		}

		if got != c.want {
			t.Errorf("%s: got %d, want %d",
				c.date, got, c.want)
		}
	}
}
