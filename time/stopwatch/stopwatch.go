package stopwatch

import (
	"fmt"
	"time"
)

type Stopwatch struct {
	startTime time.Time
	stopTime  time.Time
	beginTime time.Time
	endTime   time.Time
}

func NewStopwatch() *Stopwatch {
	return &Stopwatch{}
}

// Start starts the stopwatch
func (s *Stopwatch) Start() {
	s.startTime = time.Now()
}

// Stop stops the stopwatch
func (s *Stopwatch) Stop() {
	s.stopTime = time.Now()
}

// Begin starts a segment timer
func (s *Stopwatch) Begin() {
	s.beginTime = time.Now()
}

// End ends the segment timer
func (s *Stopwatch) End() {
	s.endTime = time.Now()
}

// SegmentDuration returns the duration from the last Begin to End
func (s *Stopwatch) SegmentDuration() time.Duration {
	if s.endTime.Equal(time.Time{}) {
		return time.Since(s.beginTime)
	} else {
		return s.endTime.Sub(s.beginTime)
	}
}

// TotalDuration returns the duration from Start to Stop
func (s *Stopwatch) TotalDuration() time.Duration {
	if s.stopTime.Equal(time.Time{}) {
		return time.Since(s.startTime)
	} else {
		return s.stopTime.Sub(s.startTime)
	}
}

// TotalString returns the total duration as a formatted string
func (s *Stopwatch) TotalString() string {
	return s.stringPretty(s.TotalDuration())
}

// SegmentString returns the segment duration as a formatted string
func (s *Stopwatch) SegmentString() string {
	return s.stringPretty(s.SegmentDuration())
}

func (s *Stopwatch) stringPretty(d time.Duration) string {
	return PrettyDuration(d)
}

func PrettyDuration(d time.Duration) string {
	seconds := d.Seconds()
	if seconds < 60 {
		return fmt.Sprintf("%f seconds", seconds)
	} else if seconds < 3600 {
		m := int64(seconds / 60)
		s := int64(seconds) % 60

		return fmt.Sprintf("%d minutes %d seconds", m, s)
	} else if seconds < 86400 {
		h := int64(seconds / 3600)
		m := (int64(seconds) % 3600) / 60
		s := int64(seconds) % 60

		return fmt.Sprintf("%d hours %d minutes %d seconds", h, m, s)
	} else {
		_d := int64(seconds / 86400)
		h := (int64(seconds) % 86400) / 3600
		m := (int64(seconds) % 3600) / 60

		return fmt.Sprintf("%d days %d hours %d minutes", _d, h, m)
	}
}
