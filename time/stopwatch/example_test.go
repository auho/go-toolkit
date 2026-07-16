package stopwatch

import (
	"fmt"
	"time"
)

func ExampleNewStopwatch() {
	s := NewStopwatch()
	s.Start()
	time.Sleep(10 * time.Millisecond)
	s.Begin()
	time.Sleep(5 * time.Millisecond)
	s.End()
	s.Stop()

	fmt.Println(s.TotalDuration() > 0)
	fmt.Println(s.SegmentDuration() > 0)
	// Output:
	// true
	// true
}

func ExamplePrettyDuration() {
	fmt.Println(PrettyDuration(3 * time.Second))
	// Output: 3.000000 seconds
}
