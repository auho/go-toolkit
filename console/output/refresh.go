package output

import (
	"fmt"
	"time"
)

func WithContent(f func() ([]string, error)) func(*Refresh) {
	return func(r *Refresh) {
		r.contentGetter = f
	}
}

func WithInterval(d time.Duration) func(*Refresh) {
	return func(r *Refresh) {
		r.intervalDuration = d
	}
}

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

func NewRefreshWithCancel(opts ...func(refresh *Refresh)) (*Refresh, func()) {
	r := NewRefresh(opts...)

	return r, func() {
		r.Stop()
	}
}

// Start 开始刷新输出，定时刷新内容到输出
func (r *Refresh) Start() {
	r.interval()
}

// Stop 结束刷新输出
// 输出内容
// 清空内容
// 停止定时输出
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

func (r *Refresh) CleanAndStart() {
	r.Start()
	r.ticker.Reset(r.intervalDuration)
}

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

func (r *Refresh) flushContent() {
	r.Lock()
	r.content = make([]string, 0)
	r.Unlock()
	r.currentLine = 0
}

func (r *Refresh) saveCursorPosition() {
	fmt.Printf("%c[s", 0x1B)
}

func (r *Refresh) restoreCursorPosition() {
	fmt.Printf("%c[u", 0x1B)
}
