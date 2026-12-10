package service

import (
	"errors"
	"fmt"
	"time"
	_ "time/tzdata"

	"pengajuan-cuti/backend/internal/model"
)

var (
	ErrInvalidLeaveDate       = errors.New("tanggal cuti tidak valid")
	ErrInvalidLeaveDateFormat = errors.New("format tanggal tidak valid")
	ErrZeroLeaveDays          = errors.New("jumlah hari cuti sama dengan nol")
	ErrInvalidDayMode         = errors.New("mode perhitungan hari tidak valid")
)

func ParseLeaveDate(value string) (time.Time, error) {
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.Time{}, fmt.Errorf("load Asia/Jakarta timezone: %w", err)
	}
	date, err := time.ParseInLocation("2006-01-02", value, location)
	if err != nil || date.Year() < 1 {
		return time.Time{}, fmt.Errorf("%w: expected YYYY-MM-DD", ErrInvalidLeaveDateFormat)
	}
	return date, nil
}

func CountLeaveDays(start, end time.Time, mode model.DayCountMode) (int, error) {
	startDate := dateAtUTC(start)
	endDate := dateAtUTC(end)
	if endDate.Before(startDate) {
		return 0, ErrInvalidLeaveDate
	}

	totalDays := int(endDate.Unix()/86400-startDate.Unix()/86400) + 1
	if mode == model.DayCountKalender {
		return totalDays, nil
	}
	if mode != model.DayCountKerja {
		return 0, ErrInvalidDayMode
	}

	workDays := totalDays / 7 * 5
	remainder := totalDays % 7
	for day := 0; day < remainder; day++ {
		weekday := startDate.AddDate(0, 0, day).Weekday()
		if weekday != time.Saturday && weekday != time.Sunday {
			workDays++
		}
	}
	if workDays == 0 {
		return 0, ErrZeroLeaveDays
	}
	return workDays, nil
}

func dateAtUTC(value time.Time) time.Time {
	year, month, day := value.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
