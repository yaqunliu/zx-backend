package utils

import "time"

func FormatAsDate(date string) string {
	if t, err := time.Parse("2006-01-02 15:04:05", date); err == nil {
		date = t.Format("2006-01-02")
	} else if t, err := time.Parse("2006-01-02", date); err == nil {
		date = t.Format("2006-01-02")
	}
	return date
}
