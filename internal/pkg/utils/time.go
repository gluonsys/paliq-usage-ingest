package utils

import (
	log "github.com/sirupsen/logrus"
	"time"
)

var (
	DefaultTimeZone             = time.UTC
	PST, _                      = time.LoadLocation("America/Los_Angeles")
	GranularityWeek             = "week"
	GranularityMonth            = "month"
	GranularityHour             = "hour"
	GranularityDay              = "day"
	Granularity15Minutes        = "15m"
	Granularity30Minutes        = "30m"
	PostgresCustomGranularities = map[string]string{
		Granularity15Minutes: "15 minutes",
		Granularity30Minutes: "30 minutes",
	}
)

func RoundDownToHours(in time.Time, roundDownBy int) time.Time {
	return in.Add(-time.Duration(roundDownBy) * time.Hour).
		Add(-time.Duration(in.Second()) * time.Second).
		Add(-time.Duration(in.Nanosecond()) * time.Nanosecond).
		Add(-time.Duration(in.Minute()) * time.Minute)
}

func RoundUpToHours(in time.Time, roundUpBy int) time.Time {
	return RoundDownToHours(in.Add(time.Duration(roundUpBy+1)*time.Hour), 1)
}

func RoundDownToMonthStart(in time.Time, roundDownBy int, locale *time.Location) time.Time {
	in = in.In(locale)
	roundedDown := in.Add(-time.Duration((in.Hour())+24*(in.Day()-1)) * time.Hour).
		Add(-time.Duration(in.Second()) * time.Second).
		Add(-time.Duration(in.Nanosecond()) * time.Nanosecond).
		Add(-time.Duration(in.Minute()) * time.Minute)
	if roundDownBy == 1 {
		return roundedDown
	} else if roundDownBy == 0 {
		return in
	} else {
		return RoundDownToMonthStart(roundedDown.Add(-1*time.Hour), roundDownBy-1, locale)
	}
}

// MonthSpan Returns the number of months spanned by start and end dates
func MonthSpan(startAt, endAt time.Time) int {
	if startAt.Year() == endAt.Year() {
		return int(endAt.Month() - startAt.Month())
	}
	if startAt.Year() < endAt.Year() {
		return 12*(endAt.Year()-startAt.Year()-1) +
			int(endAt.Month()+(12-startAt.Month()))
	}
	return -1
}

func Min(t1, t2 time.Time) time.Time {
	if t1.Before(t2) {
		return t1
	}
	return t2
}

func Max(t1, t2 time.Time) time.Time {
	if t1.After(t2) {
		return t1
	}
	return t2
}

func GetWindowEnd(start time.Time, granularity string) time.Time {
	switch granularity {
	case GranularityMonth:
		return start.AddDate(0, 1, 0).Add(-1 * time.Second)
	case GranularityHour:
		return start.Add(59 * time.Minute).Add(59 * time.Second)
	case GranularityDay:
		return start.Add(23 * time.Hour).Add(59 * time.Minute).Add(59 * time.Second)
	case GranularityWeek:
		return start.AddDate(0, 0, 7).Add(-1 * time.Second)
	case Granularity15Minutes:
		return start.Add(899 * time.Second)
	case Granularity30Minutes:
		return start.Add(1799 * time.Second)
	}
	log.Errorf(" Unknown granularity sent. Returning start as is. %s", granularity)
	return start
}
