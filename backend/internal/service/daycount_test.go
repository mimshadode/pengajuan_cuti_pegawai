package service

import (
	"errors"
	"testing"
	"time"

	"pengajuan-cuti/backend/internal/model"
)

func TestParseLeaveDate(t *testing.T) {
	date, err := ParseLeaveDate("2026-12-10")
	if err != nil {
		t.Fatalf("ParseLeaveDate() error = %v", err)
	}
	if date.Year() != 2026 || date.Month() != time.December || date.Day() != 10 {
		t.Fatalf("ParseLeaveDate() = %v, want 2026-12-10", date)
	}
	for _, invalid := range []string{"2026-02-30", "10-12-2026", "0000-01-01"} {
		if _, err := ParseLeaveDate(invalid); !errors.Is(err, ErrInvalidLeaveDateFormat) {
			t.Errorf("ParseLeaveDate(%q) error = %v, want ErrInvalidLeaveDateFormat", invalid, err)
		}
	}
}

func TestCountLeaveDays(t *testing.T) {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		start   string
		end     string
		mode    model.DayCountMode
		want    int
		wantErr error
	}{
		{name: "workweek inclusive", start: "2026-12-14", end: "2026-12-18", mode: model.DayCountKerja, want: 5},
		{name: "weekend calendar days", start: "2026-12-12", end: "2026-12-13", mode: model.DayCountKalender, want: 2},
		{name: "weekend has zero workdays", start: "2026-12-12", end: "2026-12-13", mode: model.DayCountKerja, wantErr: ErrZeroLeaveDays},
		{name: "same weekday inclusive", start: "2026-12-10", end: "2026-12-10", mode: model.DayCountKerja, want: 1},
		{name: "friday through monday", start: "2026-12-11", end: "2026-12-14", mode: model.DayCountKerja, want: 2},
		{name: "reversed dates", start: "2026-12-14", end: "2026-12-10", mode: model.DayCountKerja, wantErr: ErrInvalidLeaveDate},
		{name: "unsupported mode", start: "2026-12-10", end: "2026-12-10", mode: "UNKNOWN", wantErr: ErrInvalidDayMode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, err := time.ParseInLocation("2006-01-02", tt.start, location)
			if err != nil {
				t.Fatal(err)
			}
			end, err := time.ParseInLocation("2006-01-02", tt.end, location)
			if err != nil {
				t.Fatal(err)
			}
			got, err := CountLeaveDays(start, end, tt.mode)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("CountLeaveDays() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("CountLeaveDays() = %d, want %d", got, tt.want)
			}
		})
	}
}
