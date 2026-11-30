package domain

import "time"

type User struct {
	ID              int
	Login           string
	Name            string
	HashedPassword  string
	Level           string
	Rating          int
	CompletedSales  int
	QualityScore    int
	ProgressPercent int
	CreatedAt       time.Time
}
