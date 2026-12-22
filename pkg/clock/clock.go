// Package clock lets services inject their time source.
package clock

import "time"

// Func is a time source; nil reads the system clock.
type Func func() time.Time

// Now returns the current time in UTC.
func (f Func) Now() time.Time {
	if f == nil {
		return time.Now().UTC()
	}
	return f().UTC()
}
