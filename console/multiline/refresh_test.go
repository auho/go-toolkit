package multiline

import (
	"reflect"
	"testing"
	"time"
)

func TestNewRefresh(t *testing.T) {
	r := NewRefresh()

	if r.intervalDuration != time.Millisecond*200 {
		t.Errorf("expected default interval 200ms, got %v", r.intervalDuration)
	}

	if r.content == nil {
		t.Error("expected content to be initialized")
	}

	if len(r.content) != 0 {
		t.Errorf("expected empty content, got %v", r.content)
	}

	if r.currentLine != 0 {
		t.Errorf("expected currentLine 0, got %d", r.currentLine)
	}

	if r.isInterval {
		t.Error("expected isInterval to be false")
	}
}

func TestNewRefreshWithInterval(t *testing.T) {
	r := NewRefresh(WithInterval(time.Second))
	if r.intervalDuration != time.Second {
		t.Errorf("expected interval 1s, got %v", r.intervalDuration)
	}
}

func TestNewRefreshWithContent(t *testing.T) {
	expected := []string{"line1", "line2"}
	r := NewRefresh(WithContent(func() ([]string, error) {
		return expected, nil
	}))

	if r.contentGetter == nil {
		t.Fatal("expected contentGetter to be set")
	}

	content, err := r.contentGetter()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(content, expected) {
		t.Errorf("expected %v, got %v", expected, content)
	}
}

func TestNewRefreshWithCancel(t *testing.T) {
	r, cancel := NewRefreshWithCancel()
	if r == nil {
		t.Fatal("expected non-nil Refresh")
	}

	cancel()
}

func TestRefreshStop(t *testing.T) {
	r := NewRefresh()
	r.Print(1, "test content")

	// Verify content exists before stop
	if len(r.Content()) == 0 {
		t.Fatal("expected non-empty content before stop")
	}

	r.Stop()

	// After stop, content should be flushed
	if len(r.Content()) != 0 {
		t.Errorf("expected empty content after stop, got %v", r.Content())
	}

	// After stop, currentLine should be 0
	if r.currentLine != 0 {
		t.Errorf("expected currentLine 0 after stop, got %d", r.currentLine)
	}
}

func TestRefreshFlushContent(t *testing.T) {
	r := NewRefresh()
	r.Print(1, "a")
	r.Print(2, "b")

	r.flushContent()

	if len(r.Content()) != 0 {
		t.Errorf("expected empty content after flush, got %v", r.Content())
	}

	if r.currentLine != 0 {
		t.Errorf("expected currentLine 0 after flush, got %d", r.currentLine)
	}
}

func TestRefreshInheritsMultilineText(t *testing.T) {
	t.Run("Print", func(t *testing.T) {
		r := NewRefresh()
		r.Print(1, "hello")
		expected := []string{"hello"}
		if !reflect.DeepEqual(r.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, r.Content())
		}
	})

	t.Run("PrintNext", func(t *testing.T) {
		r := NewRefresh()
		line := r.PrintNext("appended")
		if line != 1 {
			t.Errorf("expected line 1, got %d", line)
		}
		expected := []string{"appended"}
		if !reflect.DeepEqual(r.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, r.Content())
		}
	})

	t.Run("CoverAll", func(t *testing.T) {
		r := NewRefresh()
		r.Print(1, "old")
		r.CoverAll([]string{"new1", "new2"})
		expected := []string{"new1", "new2"}
		if !reflect.DeepEqual(r.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, r.Content())
		}
	})
}

func TestNewRefreshWithZeroInterval(t *testing.T) {
	// Zero interval should default to 200ms
	r := NewRefresh(WithInterval(0))
	if r.intervalDuration != time.Millisecond*200 {
		t.Errorf("expected default interval 200ms for zero input, got %v", r.intervalDuration)
	}
}

func TestNewRefreshWithNegativeInterval(t *testing.T) {
	// Negative interval should default to 200ms
	r := NewRefresh(WithInterval(-time.Second))
	if r.intervalDuration != time.Millisecond*200 {
		t.Errorf("expected default interval 200ms for negative input, got %v", r.intervalDuration)
	}
}

func TestRefreshContentLineCountChange(t *testing.T) {
	r := NewRefresh()

	// First refresh with 3 lines of content
	r.content = []string{"line1", "line2", "line3"}
	err := r.refresh()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.currentLine != 3 {
		t.Errorf("expected currentLine 3 after first refresh, got %d", r.currentLine)
	}

	// Second refresh with 1 line (content shrunk)
	r.content = []string{"only"}
	err = r.refresh()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.currentLine != 1 {
		t.Errorf("expected currentLine 1 after refresh with fewer lines, got %d", r.currentLine)
	}

	// Third refresh with 0 lines (content cleared)
	r.content = []string{}
	err = r.refresh()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.currentLine != 0 {
		t.Errorf("expected currentLine 0 after refresh with empty content, got %d", r.currentLine)
	}
}

func TestRefreshContentLineCountIncrease(t *testing.T) {
	r := NewRefresh()

	// First refresh with 1 line
	r.content = []string{"start"}
	err := r.refresh()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.currentLine != 1 {
		t.Errorf("expected currentLine 1 after first refresh, got %d", r.currentLine)
	}

	// Second refresh with 5 lines (content grew)
	r.content = []string{"a", "b", "c", "d", "e"}
	err = r.refresh()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.currentLine != 5 {
		t.Errorf("expected currentLine 5 after refresh with more lines, got %d", r.currentLine)
	}
}
