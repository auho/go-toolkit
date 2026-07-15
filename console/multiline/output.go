package multiline

import "sync"

type MultilineText struct {
	sync.Mutex
	content []string
}

func NewMultilineText() *MultilineText {
	return &MultilineText{}
}

// CoverAll replaces all content with the provided string slices.
func (m *MultilineText) CoverAll(sss ...[]string) {
	m.Lock()
	defer m.Unlock()

	m.content = []string{}
	for _, ss := range sss {
		m.content = append(m.content, ss...)
	}
}

// Print sets the content at the specified line.
// line is 1-based.
// Returns the line number where the content was placed.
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

// PrintNext appends content to the end and returns the line number of the new content.
func (m *MultilineText) PrintNext(s string) int {
	m.Lock()
	defer m.Unlock()

	m.content = append(m.content, s)

	return len(m.content)
}

// Content returns a copy of all content lines.
func (m *MultilineText) Content() []string {
	m.Lock()
	defer m.Unlock()

	result := make([]string, len(m.content))
	copy(result, m.content)

	return result
}
