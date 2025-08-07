package utils

import (
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	"time"
)

const (
	FromParam = "from"
	ToParam   = "to"
)

func GetRequestDatesWindow(request *http.Request) (string, string, time.Time, time.Time) {
	var fromDate, toDate time.Time
	now := time.Now()
	from := chi.URLParam(request, FromParam)
	if from == "" {
		from = "2"
	}
	monthsBack, err := strconv.Atoi(from)
	if err != nil { // try date rfc 33369
		fromDate, err = time.Parse(time.RFC3339, from)
		if err != nil { // Neither months back, nor proper date
			fromDate = RoundDownToMonthStart(now, 2, DefaultTimeZone)
		}
	} else {
		fromDate = RoundDownToMonthStart(now, monthsBack, DefaultTimeZone)
	}
	to := chi.URLParam(request, ToParam)
	if to == "" {
		to = "1"
	}
	monthsTo, err := strconv.Atoi(to)
	if err != nil { // try date rfc 33369
		toDate, err = time.Parse(time.RFC3339, to)
		if err != nil { // Neither months back, nor proper date
			toDate = RoundDownToMonthStart(now, 1, DefaultTimeZone)
		}
	} else {
		toDate = RoundDownToMonthStart(now, monthsTo, DefaultTimeZone)
	}
	return from, to, fromDate, toDate
}
