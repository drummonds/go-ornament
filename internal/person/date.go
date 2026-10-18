package person

import (
	"fmt"
	"time"
)

// Date is a day, month or year as the record knows it: an ISO 8601 prefix,
// "1894-10-14", "1894-10" or "1894". Empty means unknown. ISO prefixes sort
// chronologically as strings.
type Date string

var dateLayouts = map[int]string{4: "2006", 7: "2006-01", 10: "2006-01-02"}

// Validate rejects anything that is not an ISO prefix of a real date.
func (d Date) Validate() error {
	if d == "" {
		return nil
	}
	layout, ok := dateLayouts[len(d)]
	if !ok {
		return fmt.Errorf("date %q: want YYYY, YYYY-MM or YYYY-MM-DD", d)
	}
	if _, err := time.Parse(layout, string(d)); err != nil {
		return fmt.Errorf("date %q: %w", d, err)
	}
	return nil
}

// Format writes the date as prose at its own precision: "14 October 1894",
// "October 1894", "1894".
func (d Date) Format() string {
	layout, ok := dateLayouts[len(d)]
	if !ok {
		return string(d)
	}
	t, err := time.Parse(layout, string(d))
	if err != nil {
		return string(d)
	}
	switch len(d) {
	case 4:
		return t.Format("2006")
	case 7:
		return t.Format("January 2006")
	default:
		return t.Format("2 January 2006")
	}
}

// Year is the year alone, or "" when unknown.
func (d Date) Year() string {
	if len(d) < 4 {
		return ""
	}
	return string(d[:4])
}

// UnmarshalText keeps the scalar as written, so a YAML timestamp is not
// re-rendered; Validate runs at load.
func (d *Date) UnmarshalText(b []byte) error {
	*d = Date(b)
	return nil
}
