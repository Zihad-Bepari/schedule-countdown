package util

import (
	"fmt"
	"strings"
	"time"
)

func ParseTime(input string, loc *time.Location) (time.Time, error) {
	input = strings.TrimSpace(input)
	layouts := []string{"3:04 PM", "3:04PM", "15:04"}
	var t time.Time
	var err error
	for _, l := range layouts {
		t, err = time.ParseInLocation(l, input, loc)
		if err == nil {
			now := time.Now().In(loc)
			t = time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, loc)
			if t.Before(now) {
				t = t.Add(24 * time.Hour)
			}
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time format")
}

func FormatHMS(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
