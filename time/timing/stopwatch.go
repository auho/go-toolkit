package timing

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

// Start 启动 Stopwatch
func (s *Stopwatch) Start() {
	s.startTime = time.Now()
}

// Stop 停止 Stopwatch
func (s *Stopwatch) Stop() {
	s.stopTime = time.Now()
}

// Begin 开始一小段计时
func (s *Stopwatch) Begin() {
	s.beginTime = time.Now()
}

// End 结束一小段计时
func (s *Stopwatch) End() {
	s.endTime = time.Now()
}

// SegmentDuration 从上一个小段 Begin 到结束的时长
func (s *Stopwatch) SegmentDuration() time.Duration {
	if s.endTime == (time.Time{}) {
		return time.Now().Sub(s.beginTime)
	} else {
		return s.endTime.Sub(s.beginTime)
	}
}

// TotalDuration 从启动到停止的时长
func (s *Stopwatch) TotalDuration() time.Duration {
	if s.stopTime == (time.Time{}) {
		return time.Now().Sub(s.startTime)
	} else {
		return s.stopTime.Sub(s.startTime)
	}
}

// StringStartToStop 从启动到停止的时长
func (s *Stopwatch) StringStartToStop() string {
	return s.stringPretty(s.TotalDuration())
}

// StringBeginToEnd 从开始到结束的时长
func (s *Stopwatch) StringBeginToEnd() string {
	return s.stringPretty(s.SegmentDuration())
}

func (s *Stopwatch) stringPretty(d time.Duration) string {
	return PrettyDuration(d)
}

func PrettyDuration(d time.Duration) string {
	seconds := d.Seconds()
	if seconds < 60 {
		return fmt.Sprintf("%f 秒", seconds)
	} else if seconds < 3600 {
		m := int64(seconds / 60)
		s := int64(seconds) % 60

		return fmt.Sprintf("%d 分 %d 秒", m, s)
	} else if seconds < 86400 {
		h := int64(seconds / 3600)
		m := (int64(seconds) % 3600) / 60
		s := int64(seconds) % 60

		return fmt.Sprintf("%d 小时 %d 分 %d 秒", h, m, s)
	} else {
		_d := int64(seconds / 86400)
		h := (int64(seconds) % 86400) / 3600
		m := (int64(seconds) % 3600) / 60

		return fmt.Sprintf("%d 天 %d 小时 %d 分", _d, h, m)
	}
}
