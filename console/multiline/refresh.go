package multiline

import (
	"fmt"
	"time"
)

// WithContent sets a dynamic content getter for the refresh loop.
// When set, the refresh loop calls this function to obtain content instead of using the internal buffer.
func WithContent(f func() ([]string, error)) func(*Refresh) {
	return func(r *Refresh) {
		r.contentGetter = f
	}
}

// WithInterval sets the refresh interval. Defaults to 200ms if not set or <= 0.
func WithInterval(d time.Duration) func(*Refresh) {
	return func(r *Refresh) {
		r.intervalDuration = d
	}
}

// Refresh manages periodic terminal output with ANSI cursor control.
// It embeds MultilineText for content management and supports dynamic content via WithContent.
type Refresh struct {
	MultilineText
	isInterval       bool
	currentLine      int
	intervalDuration time.Duration
	ticker           *time.Ticker
	done             chan struct{}
	contentGetter    func() ([]string, error)
	lastRefreshTime  time.Time
}

// NewRefresh creates a Refresh with the given options.
// Default interval is 200ms if not specified or <= 0.
func NewRefresh(opts ...func(*Refresh)) *Refresh {
	r := &Refresh{}

	for _, o := range opts {
		o(r)
	}

	if r.intervalDuration <= 0 {
		r.intervalDuration = time.Millisecond * 200
	}

	r.content = make([]string, 0)
	r.ticker = time.NewTicker(r.intervalDuration)
	r.done = make(chan struct{})
	r.lastRefreshTime = time.Now()

	return r
}

// NewRefreshWithCancel creates a Refresh and returns a cancel function that stops the refresh loop.
func NewRefreshWithCancel(opts ...func(refresh *Refresh)) (*Refresh, func()) {
	r := NewRefresh(opts...)

	return r, func() {
		r.Stop()
	}
}

// Start begins periodic refresh of content to terminal output.
func (r *Refresh) Start() {
	r.interval()
}

// Stop terminates the refresh loop.
// It outputs the final content, clears the buffer, and stops the ticker.
func (r *Refresh) Stop() {
	err := r.refresh()
	if err != nil {
		fmt.Printf("[Error] %s\n", err)
	}

	r.flushContent()
	if r.isInterval {
		r.isInterval = false
		close(r.done)
	}
	r.ticker.Stop()
}

// CleanAndStart resets the ticker and starts the refresh loop.
func (r *Refresh) CleanAndStart() {
	r.Start()
	r.ticker.Reset(r.intervalDuration)
}

// refresh outputs all content lines to the terminal using ANSI escape codes.
// It handles cursor positioning, content rendering (green text), and clearing residual lines.
func (r *Refresh) refresh() error {
	var err error
	var content []string
	var contentLen int
	if r.contentGetter == nil {
		r.Lock()
		contentLen = len(r.content)
		content = make([]string, contentLen)
		copy(content, r.content)
		r.Unlock()
	} else {
		content, err = r.contentGetter()
		if err != nil {
			return err
		}

		contentLen = len(content)
	}

	oldCurrentLine := r.currentLine

	if r.currentLine == 0 {
		for i := 0; i < contentLen; i++ {
			fmt.Printf("%c[1B\r\n", 0x1B)
			r.currentLine += 1
		}
	} else if contentLen > r.currentLine {
		for i := 0; i < contentLen-r.currentLine; i++ {
			fmt.Printf("%c[1B\r\n", 0x1B)
			r.currentLine += 1
		}
	}

	fmt.Printf("%c[%dA", 0x1B, r.currentLine+1)
	r.currentLine = 0

	for _, s := range content {
		fmt.Printf("%c[1B\r%c[K%c[1;40;32m%s%c[0m", 0x1B, 0x1B, 0x1B, s, 0x1B)
		r.currentLine += 1
	}

	fmt.Printf("%c[1B\r", 0x1B)

	// Clear residual lines when content shrinks
	if contentLen < oldCurrentLine {
		residual := oldCurrentLine - contentLen
		for i := 0; i < residual; i++ {
			fmt.Printf("%c[K%c[1B", 0x1B, 0x1B)
		}
		fmt.Printf("%c[K", 0x1B)
		fmt.Printf("%c[%dA", 0x1B, residual)
	}

	r.lastRefreshTime = time.Now()

	return nil
}

// interval starts a background goroutine that refreshes content at the configured interval.
func (r *Refresh) interval() {
	if r.isInterval {
		return
	}

	r.isInterval = true
	r.done = make(chan struct{})

	go func() {
		err := r.refresh()
		if err != nil {
			fmt.Printf("[Error] %s\n", err)
		}

		for {
			select {
			case <-r.done:
				return
			case _, ok := <-r.ticker.C:
				if !ok {
					return
				}

				err = r.refresh()
				if err != nil {
					fmt.Printf("[Error] %s\n", err)
				}
			}
		}
	}()
}

// flushContent clears the content buffer and resets the cursor position.
func (r *Refresh) flushContent() {
	r.Lock()
	r.content = make([]string, 0)
	r.Unlock()
	r.currentLine = 0
}

// saveCursorPosition saves the current terminal cursor position.
func (r *Refresh) saveCursorPosition() {
	fmt.Printf("%c[s", 0x1B)
}

// restoreCursorPosition restores the previously saved terminal cursor position.
func (r *Refresh) restoreCursorPosition() {
	fmt.Printf("%c[u", 0x1B)
}
