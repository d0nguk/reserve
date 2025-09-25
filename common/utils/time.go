package utils

import (
	"fmt"
	"time"
)

func ConvertTimestampToSpanTime(t time.Time) string {
	year := t.Year()
	month := t.Month()
	day := t.Day()
	hour := t.Hour()
	minute := t.Minute()
	second := t.Second()

	return fmt.Sprintf("[%d-%02d-%02d %02d:%02d:%02d]", year, month, day, hour, minute, second)
}
