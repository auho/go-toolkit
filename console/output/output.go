package output

import "sync"

type MultilineText struct {
	sync.Mutex
	content []string
}

func NewMultilineText() *MultilineText {
	return &MultilineText{}
}

// CoverAll 覆盖全部内容
func (m *MultilineText) CoverAll(sss ...[]string) {
	m.Lock()
	defer m.Unlock()

	m.content = []string{}
	for _, ss := range sss {
		m.content = append(m.content, ss...)
	}
}

// Print 在第几行打印内容
// line 从 1 开始
// return 内容所在行号
func (m *MultilineText) Print(line int, s string) int {
	m.Lock()
	defer m.Unlock()

	if line <= 0 {
		line = 1
	}

	contentLen := len(m.content)
	if line > contentLen {
		for i := 1; i < line-contentLen; i++ {
			m.content = append(m.content, "")
		}
		m.content = append(m.content, s)
	} else {
		m.content[line-1] = s
	}

	return line
}

func (m *MultilineText) PrintNext(s string) int {
	m.Lock()
	defer m.Unlock()

	m.content = append(m.content, s)

	return len(m.content)
}

func (m *MultilineText) Content() []string {
	m.Lock()
	defer m.Unlock()

	result := make([]string, len(m.content))
	copy(result, m.content)

	return result
}
