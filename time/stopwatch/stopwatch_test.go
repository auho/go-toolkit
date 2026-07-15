package stopwatch

import (
	"fmt"
	"testing"
	"time"
)

func TestOne(t *testing.T) {
	d := NewStopwatch()

	d.Start()
	d.Begin()

	for i := 0; i < 10; i++ {
		time.Sleep(time.Millisecond * 100)
		fmt.Println(d.SegmentString())
		time.Sleep(time.Millisecond * 100)
	}

	d.End()
	fmt.Println(d.SegmentString())

	fmt.Println(d.TotalString())

	d.Stop()

	fmt.Println(d.TotalString())
}

func TestStringPretty(t *testing.T) {
	d := NewStopwatch()
	d.Start()

	fmt.Println(d.stringPretty(time.Second * 59))
	fmt.Println(d.stringPretty(time.Second * 3599))
	fmt.Println(d.stringPretty(time.Second * 86399))
	fmt.Println(d.stringPretty(time.Second * 9999999))
}
