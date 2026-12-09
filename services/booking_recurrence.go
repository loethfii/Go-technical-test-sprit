package services

import (
	"strings"
	"time"

	rrule "github.com/teambition/rrule-go"
	"user-management-go/dto"
)

// Bound both count and search horizon so hostile sparse rules cannot scan indefinitely.
func recurrenceStarts(in *dto.BookingSeriesInput) ([]time.Time, error) {
	zone := in.Timezone.Value
	if zone == "" {
		zone = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, dto.BadRequest("timezone must be a valid IANA timezone")
	}
	if in.DurationMinutes.Value < 1 || in.DurationMinutes.Value > 1440 {
		return nil, dto.BadRequest("duration_minutes must be between 1 and 1440")
	}
	if in.StartsAt.Value.Nanosecond() != 0 {
		return nil, dto.BadRequest("recurring starts_at must use second precision")
	}
	text := strings.TrimPrefix(strings.TrimSpace(in.RecurrenceRule.Value), "RRULE:")
	allowed := map[string]bool{"FREQ": true, "INTERVAL": true, "COUNT": true, "UNTIL": true, "BYDAY": true, "BYMONTHDAY": true, "BYMONTH": true, "BYSETPOS": true, "WKST": true}
	seen := map[string]bool{}
	for _, part := range strings.Split(text, ";") {
		pair := strings.SplitN(part, "=", 2)
		if len(pair) != 2 || !allowed[pair[0]] || seen[pair[0]] {
			return nil, dto.BadRequest("Invalid or unsupported RRULE property")
		}
		seen[pair[0]] = true
	}
	if seen["COUNT"] == seen["UNTIL"] {
		return nil, dto.BadRequest("RRULE requires exactly one of COUNT or UNTIL")
	}
	opts, err := rrule.StrToROptionInLocation(text, loc)
	if err != nil {
		return nil, dto.BadRequest("Invalid RRULE")
	}
	if opts.Freq != rrule.DAILY && opts.Freq != rrule.WEEKLY && opts.Freq != rrule.MONTHLY {
		return nil, dto.BadRequest("RRULE FREQ must be DAILY, WEEKLY or MONTHLY")
	}
	if opts.Interval < 0 || (seen["INTERVAL"] && opts.Interval == 0) || (seen["COUNT"] && (opts.Count < 1 || opts.Count > 100)) {
		return nil, dto.BadRequest("RRULE count must be 1–100 and interval must be positive")
	}
	start := in.StartsAt.Value.In(loc)
	horizon := start.AddDate(1, 0, 0)
	if seen["UNTIL"] && (opts.Until.Before(start) || opts.Until.After(horizon)) {
		return nil, dto.BadRequest("RRULE UNTIL must be within one year of starts_at")
	}
	opts.Dtstart = start
	if !seen["UNTIL"] {
		opts.Until = horizon
	}
	rule, err := rrule.NewRRule(*opts)
	if err != nil {
		return nil, dto.BadRequest("Invalid RRULE bounds")
	}
	next := rule.Iterator()
	items := []time.Time{}
	for {
		at, ok := next()
		if !ok {
			break
		}
		items = append(items, at)
		if len(items) > 100 {
			return nil, dto.BadRequest("RRULE exceeds 100 occurrences")
		}
	}
	if len(items) == 0 || !items[0].Equal(start) || (seen["COUNT"] && len(items) != opts.Count) {
		return nil, dto.BadRequest("RRULE must include starts_at and finish within one year")
	}
	return items, nil
}
