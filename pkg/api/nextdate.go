package api

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

var (
	ErrEmpty         = errors.New("empty string provided for")
	ErrInvalidFormat = errors.New("invalid format")
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("%w repeat rule", ErrEmpty)
	}

	start, err := time.Parse(LAYOUT, dstart)
	if err != nil {
		return "", err
	}

	start = start.Truncate(24 * time.Hour)
	now = now.Truncate(24 * time.Hour)

	if repeat == "y" {
		for {
			start = start.AddDate(1, 0, 0)
			if afterNow(start, now) {
				return start.Format(LAYOUT), nil
			}
		}
	}

	rule, params, ok := strings.Cut(repeat, " ")
	if !ok {
		return "", ErrInvalidFormat
	}

	switch rule {

	case "d":
		validated, err := validateParamsForSegment(params, 1, 400)
		if err != nil {
			return "", err
		}
		if len(validated) != 1 {
			return "", ErrInvalidFormat
		}
		interval := validated[0]

		for {
			start = start.AddDate(0, 0, interval)
			if afterNow(start, now) {
				return start.Format(LAYOUT), nil
			}
		}

	case "w":
		weekdays, err := validateParamsForSegment(params, 1, 7)
		if err != nil {
			return "", err
		}

		for {
			start = start.AddDate(0, 0, 1)
			if afterNow(start, now) {
				for _, weekday := range weekdays {
					startwd := int(start.Weekday())
					if startwd == 0 {
						startwd = 7
					}
					if weekday == startwd {
						return start.Format(LAYOUT), nil
					}
				}
			}
		}

	case "m":
		daysMonths := strings.Split(params, " ")
		mode := len(daysMonths)

		if mode < 1 || mode > 2 {
			return "", ErrInvalidFormat
		}

		days, err := validateParamsForSegment(
			daysMonths[0], -2, 31)
		if err != nil {
			return "", err
		}

		if now.After(start) {
			start = now
		}

		months := make([]int, 12)
		for i := range 12 {
			months[i] = i + 1
		}

		if mode == 2 {
			months, err = validateParamsForSegment(
				daysMonths[1], 1, 12)
			if err != nil {
				return "", err
			}
		}

		minDiff := 366 * 24 * time.Hour
		var next time.Time
		for _, month := range months {
			for _, day := range days {
				newDate := makeDate(start.Year(), month, 1)

				if day < 0 {
					newDate = newDate.AddDate(0, 1, day)
				} else {
					for {
						newDate = newDate.AddDate(0, 0, 1)
						if newDate.Day() == day {
							break
						}
					}
				}

				if newDate.Before(start) || newDate.Equal(start) {
					newDate = newDate.AddDate(1, 0, 0)
					if day < 0 {
						newDate = newDate.AddDate(0, 0, -newDate.Day()+1)
						newDate = newDate.AddDate(0, 1, day)
					}
				}

				if diff := newDate.Sub(start); diff < minDiff {
					minDiff = diff
					next = newDate
				}
			}
		}

		return next.Format(LAYOUT), nil
	}

	return "", ErrInvalidFormat
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func validateParamsForSegment(params string, from int, to int) ([]int, error) {
	paramsSlice := strings.Split(params, ",")
	intParamsSlice := []int{}
	checkDuplicates := make(map[int]struct{})

	for _, param := range paramsSlice {
		intParam, err := strconv.Atoi(param)
		if err != nil {
			return []int{}, err
		}

		if intParam < from || intParam > to || intParam == 0 {
			return []int{}, fmt.Errorf("%w: expected %d...%d exclude 0, got %d in %v",
				ErrInvalidFormat, from, to, intParam, paramsSlice)
		}

		if _, exist := checkDuplicates[intParam]; exist {
			return []int{}, fmt.Errorf("%w in %v", ErrInvalidFormat, paramsSlice)
		}
		checkDuplicates[intParam] = struct{}{}

		intParamsSlice = append(intParamsSlice, intParam)
	}

	return intParamsSlice, nil
}

func makeDate(y, m, d int) time.Time {
	return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
}
