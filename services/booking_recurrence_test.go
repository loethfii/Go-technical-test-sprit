package services

import (
	"testing"
	"time"
	"user-management-go/dto"
)

func TestRecurringBoundsAndTimezone(t *testing.T) {
	start := time.Date(2027, 3, 13, 9, 0, 0, 0, time.FixedZone("EST", -5*3600))
	input := func(rule string) *dto.BookingSeriesInput {
		return &dto.BookingSeriesInput{StartsAt: dto.Present(start), Timezone: dto.Present("America/New_York"), DurationMinutes: dto.Present(60), RecurrenceRule: dto.Present(rule)}
	}
	dates, err := recurrenceStarts(input("FREQ=DAILY;COUNT=3"))
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range dates {
		if at.Hour() != 9 {
			t.Fatal("recurrence drifted across DST")
		}
	}
	if dates[1].Sub(dates[0]) != 23*time.Hour {
		t.Fatal("expected timezone-aware daily recurrence")
	}
	for _, rule := range []string{"FREQ=DAILY", "FREQ=DAILY;COUNT=0", "FREQ=DAILY;COUNT=-1", "FREQ=DAILY;COUNT=101", "FREQ=DAILY;INTERVAL=0;COUNT=2", "FREQ=SECONDLY;COUNT=2", "FREQ=DAILY;COUNT=2;UNTIL=20270315T140000Z", "FREQ=MONTHLY;BYMONTH=2;BYMONTHDAY=30;COUNT=1", "FREQ=DAILY;UNTIL=20290315T140000Z", "FREQ=DAILY;COUNT=2;COUNT=3", "FREQ=DAILY;COUNT=2\nRRULE:FREQ=DAILY"} {
		if _, err := recurrenceStarts(input(rule)); err == nil {
			t.Errorf("accepted invalid/unbounded rule %q", rule)
		}
	}
}
