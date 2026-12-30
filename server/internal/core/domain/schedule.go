package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"server/internal/core/apperr"
)

const (
	MaxScheduleNameLen = 128
	MaxTimezoneLen     = 64
)

type ScheduleWindow struct {
	Days  []string `json:"days" minItems:"1" maxItems:"7"`
	Start string   `json:"start"`
	End   string   `json:"end"`
}

// A nil *ScheduleRef inherits the next schedule. A local reference either
// names a schedule or explicitly allows all hours (no ID).
type ScheduleRef struct {
	ID *int64
}

func (s *ScheduleRef) AlwaysOn() bool {
	return s != nil && s.ID == nil
}

func (s *ScheduleRef) ScheduleID() *int64 {
	if s == nil {
		return nil
	}
	return s.ID
}

type Schedule struct {
	ID             int64
	Name, Timezone string
	Windows        []ScheduleWindow
}

func (s Schedule) Validate() error {
	if s.Name == "" || utf8.RuneCountInString(s.Name) > MaxScheduleNameLen || len(s.Windows) == 0 {
		return fmt.Errorf("%w: schedule needs a name and time intervals", apperr.ErrInvalidArgument)
	}
	if s.Timezone == "" || s.Timezone == "Local" || len(s.Timezone) > MaxTimezoneLen {
		return fmt.Errorf("%w: invalid timezone", apperr.ErrInvalidArgument)
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return fmt.Errorf("%w: unknown timezone", apperr.ErrInvalidArgument)
	}
	byDay := map[string][]ScheduleWindow{}
	for _, w := range s.Windows {
		_, startErr := time.Parse("15:04", w.Start)
		_, endErr := time.Parse("15:04", w.End)
		if len(w.Days) == 0 || len(w.Start) != 5 || len(w.End) != 5 || startErr != nil || (endErr != nil && w.End != "24:00") || w.Start >= w.End {
			return fmt.Errorf("%w: invalid time interval", apperr.ErrInvalidArgument)
		}
		for _, day := range w.Days {
			switch day {
			case "mon", "tue", "wed", "thu", "fri", "sat", "sun":
			default:
				return fmt.Errorf("%w: invalid weekday", apperr.ErrInvalidArgument)
			}
			for _, other := range byDay[day] {
				if w.Start < other.End && other.Start < w.End {
					return fmt.Errorf("%w: overlapping time intervals", apperr.ErrInvalidArgument)
				}
			}
			byDay[day] = append(byDay[day], w)
		}
	}
	return nil
}

// Compare local wall time, including both occurrences of a repeated DST hour.
func (s Schedule) ActiveAt(at time.Time) bool {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return false
	}
	local := at.In(loc)
	day, clock := strings.ToLower(local.Format("Mon")), local.Format("15:04")
	for _, w := range s.Windows {
		if w.Start <= clock && clock < w.End && slices.Contains(w.Days, day) {
			return true
		}
	}
	return false
}
