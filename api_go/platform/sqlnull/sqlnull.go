// Package sqlnull translates between columns that may be NULL and plain Go values.
package sqlnull

import (
	"database/sql"
	"time"
)

// Text stores an empty text as NULL.
func Text[T ~string](value T) sql.NullString {
	return sql.NullString{String: string(value), Valid: value != ""}
}

// TextOf stores only nil as NULL.
func TextOf(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func TextPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

func Time(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *value, Valid: true}
}

func TimePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func Int(value *int) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(*value), Valid: true}
}

func IntPtr(value sql.NullInt32) *int {
	if !value.Valid {
		return nil
	}
	number := int(value.Int32)
	return &number
}

func Float(value *float64) sql.NullFloat64 {
	if value == nil {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: *value, Valid: true}
}

func FloatPtr(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	return &value.Float64
}

// Strings turns ids into the texts that queries take.
func Strings[T ~string](values []T) []string {
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = string(value)
	}
	return texts
}
