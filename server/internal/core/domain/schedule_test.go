package domain

import (
	"errors"
	"testing"
	"time"

	"server/internal/core/apperr"
)

func TestScheduleValidation(t *testing.T) {
	valid := ScheduleWindow{Days: []string{"mon", "fri"}, Start: "10:00", End: "12:00"}
	for _, tt := range []struct {
		name  string
		zone  string
		slot  ScheduleWindow
		valid bool
	}{
		{"adjacent", "UTC", ScheduleWindow{[]string{"mon"}, "12:00", "24:00"}, true},
		{"different days", "Europe/Kyiv", ScheduleWindow{[]string{"thu"}, "10:00", "12:00"}, true},
		{"overlap", "UTC", ScheduleWindow{[]string{"mon", "wed"}, "09:00", "10:01"}, false},
		{"duplicate day", "UTC", ScheduleWindow{[]string{"sat", "sat"}, "09:00", "11:00"}, false},
		{"weekday", "UTC", ScheduleWindow{[]string{"abc"}, "12:00", "15:00"}, false},
		{"local", "Local", valid, false},
		{"zone", "Europe/Invalid", valid, false},
		{"malformed", "UTC", ScheduleWindow{[]string{"fri"}, "5:01", "09:00"}, false},
		{"overnight", "UTC", ScheduleWindow{[]string{"fri"}, "23:00", "02:00"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := (Schedule{Name: "School", Timezone: tt.zone, Windows: []ScheduleWindow{valid, tt.slot}}).Validate()
			if (err == nil) != tt.valid || err != nil && !errors.Is(err, apperr.ErrInvalidArgument) {
				t.Fatalf("validation: %v", err)
			}
		})
	}
}

func TestScheduleActiveAt(t *testing.T) {
	s := Schedule{Timezone: "America/New_York", Windows: []ScheduleWindow{{[]string{"sun"}, "01:00", "01:45"}}}
	for _, tt := range []struct {
		at   string
		want bool
	}{
		{"2026-11-01T04:59:59Z", false},
		{"2026-11-01T05:00:00Z", true},
		{"2026-11-01T05:45:00Z", false},
		{"2026-11-01T06:30:00Z", true},
		{"2026-11-02T06:30:00Z", false},
	} {
		at, err := time.Parse(time.RFC3339, tt.at)
		if err != nil {
			t.Fatal(err)
		}
		if s.ActiveAt(at) != tt.want {
			t.Errorf("wrong state at %s", tt.at)
		}
	}
}
