package times

import (
	"fmt"
	"time"
)

func TimeFunc() {
	p := fmt.Println
	t := time.Now()
	p(t)
	p(t.Year())
	p(t.Month())
	p(t.Day())
	p(t.Hour())
	p(t.Minute())
	p(t.Second())
	p(t.Nanosecond())
	p(t.Location())
	p(t.Weekday())

	then := time.Date(2027, 11, 11, 20, 34, 58, 554545454, time.UTC)
	p(then)
	then = then.AddDate(1, 0, 0)
	p(then)

	p("The is before than now: ", then.Before(time.Now()))
	p("The is after than now: ", then.After(time.Now()))
	p("The is equal to now: ", then.Equal(time.Now()))

	diff := then.Sub(time.Now())
	p(diff)
	p(diff.Hours())
	p(diff.Minutes())
	p(diff.Seconds())
	p(diff.Nanoseconds())
}
