package multiline

import (
	"reflect"
	"testing"
)

func TestNewMultilineText(t *testing.T) {
	m := NewMultilineText()
	if m == nil {
		t.Fatal("NewMultilineText() returned nil")
	}
	if len(m.Content()) != 0 {
		t.Errorf("expected empty content, got %v", m.Content())
	}
}

func TestMultilineTextPrint(t *testing.T) {
	t.Run("first line", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(1, "hello")
		expected := []string{"hello"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("fill gap with empty lines", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(5, "hello")
		expected := []string{"", "", "", "", "hello"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("line 5 after line 3 fills partial gap", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(3, "line3")
		m.Print(5, "line5")
		expected := []string{"", "", "line3", "", "line5"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("zero or negative line defaults to 1", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(0, "zero")
		expected := []string{"zero"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("negative line defaults to 1", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(-5, "negative")
		expected := []string{"negative"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("overwrite existing line", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(1, "first")
		m.Print(1, "second")
		expected := []string{"second"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("print multiple lines sequentially", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(1, "a")
		m.Print(2, "b")
		m.Print(3, "c")
		expected := []string{"a", "b", "c"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})
}

func TestMultilineTextPrintNext(t *testing.T) {
	t.Run("sequential append", func(t *testing.T) {
		m := NewMultilineText()
		line1 := m.PrintNext("first")
		line2 := m.PrintNext("second")
		line3 := m.PrintNext("third")

		if line1 != 1 {
			t.Errorf("expected line 1, got %d", line1)
		}
		if line2 != 2 {
			t.Errorf("expected line 2, got %d", line2)
		}
		if line3 != 3 {
			t.Errorf("expected line 3, got %d", line3)
		}
		expected := []string{"first", "second", "third"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("after print", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(3, "existing")
		line := m.PrintNext("appended")
		if line != 4 {
			t.Errorf("expected line 4, got %d", line)
		}
		expected := []string{"", "", "existing", "appended"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})
}

func TestMultilineTextCoverAll(t *testing.T) {
	t.Run("single slice", func(t *testing.T) {
		m := NewMultilineText()
		m.CoverAll([]string{"a", "b", "c"})
		expected := []string{"a", "b", "c"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("multiple slices", func(t *testing.T) {
		m := NewMultilineText()
		m.CoverAll([]string{"a", "b"}, []string{"c", "d"})
		expected := []string{"a", "b", "c", "d"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("overwrite existing content", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(1, "old")
		m.CoverAll([]string{"new"})
		expected := []string{"new"}
		if !reflect.DeepEqual(m.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, m.Content())
		}
	})

	t.Run("empty args clears content", func(t *testing.T) {
		m := NewMultilineText()
		m.Print(1, "something")
		m.CoverAll()
		if len(m.Content()) != 0 {
			t.Errorf("expected empty content, got %v", m.Content())
		}
	})
}

func TestMultilineTextContent(t *testing.T) {
	m := NewMultilineText()
	m.Print(1, "a")
	m.Print(2, "b")

	content := m.Content()
	expected := []string{"a", "b"}
	if !reflect.DeepEqual(content, expected) {
		t.Errorf("expected %v, got %v", expected, content)
	}
}