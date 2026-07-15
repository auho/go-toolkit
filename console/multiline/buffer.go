package multiline

import "sync"

type Buffer struct {
	sync.Mutex
	content []string
}

func NewBuffer() *Buffer {
	return &Buffer{}
}

// CoverAll replaces all content with the provided string slices.
func (b *Buffer) CoverAll(sss ...[]string) {
	b.Lock()
	defer b.Unlock()

	b.content = []string{}
	for _, ss := range sss {
		b.content = append(b.content, ss...)
	}
}

// Print sets the content at the specified line.
// line is 1-based.
// Returns the line number where the content was placed.
func (b *Buffer) Print(line int, s string) int {
	b.Lock()
	defer b.Unlock()

	if line <= 0 {
		line = 1
	}

	contentLen := len(b.content)
	if line > contentLen {
		for i := 1; i < line-contentLen; i++ {
			b.content = append(b.content, "")
		}
		b.content = append(b.content, s)
	} else {
		b.content[line-1] = s
	}

	return line
}

// PrintNext appends content to the end and returns the line number of the new content.
func (b *Buffer) PrintNext(s string) int {
	b.Lock()
	defer b.Unlock()

	b.content = append(b.content, s)

	return len(b.content)
}

// Content returns a copy of all content lines.
func (b *Buffer) Content() []string {
	b.Lock()
	defer b.Unlock()

	result := make([]string, len(b.content))
	copy(result, b.content)

	return result
}
