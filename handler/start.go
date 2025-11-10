package handler

import (
	"html/template"
	"net/http"
	"strconv"
	"time"

	"myproject/util"
)

var countdownTmpl = template.Must(template.ParseFiles("frontend/countdown.html"))

func StartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	startInput := r.FormValue("start")
	durationInput := r.FormValue("duration")

	loc := time.Now().Location()

	startTime, err := util.ParseTime(startInput, loc)
	if err != nil {
		http.Error(w, "Invalid start time format", 400)
		return
	}

	durationHours, err := strconv.ParseFloat(durationInput, 64)
	if err != nil {
		http.Error(w, "Invalid duration format", 400)
		return
	}
	duration := time.Duration(durationHours * float64(time.Hour))

	now := time.Now()
	var remaining time.Duration
	if now.Before(startTime) {
		remaining = startTime.Sub(now) + duration
	} else if now.Before(startTime.Add(duration)) {
		remaining = startTime.Add(duration).Sub(now)
	} else {
		remaining = 0
	}

	countdownTmpl.Execute(w, map[string]interface{}{
		"Label":            "Remaining Time",
		"Remaining":        util.FormatHMS(remaining),
		"RemainingSeconds": int(remaining.Seconds()),
	})
}
