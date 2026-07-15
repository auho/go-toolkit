package multiline

import (
	"reflect"
	"testing"
)

func TestNewBuffer(t *testing.T) {
	b := NewBuffer()
	if b == nil {
		t.Fatal("NewBuffer() returned nil")
	}
	if len(b.Content()) != 0 {
		t.Errorf("expected empty content, got %v", b.Content())
	}
}

func TestBufferPrint(t *testing.T) {
	t.Run("first line", func(t *testing.T) {
		b := NewBuffer()
		b.Print(1, "hello")
		expected := []string{"hello"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("fill gap with empty lines", func(t *testing.T) {
		b := NewBuffer()
		b.Print(5, "hello")
		expected := []string{"", "", "", "", "hello"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("line 5 after line 3 fills partial gap", func(t *testing.T) {
		b := NewBuffer()
		b.Print(3, "line3")
		b.Print(5, "line5")
		expected := []string{"", "", "line3", "", "line5"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("zero or negative line defaults to 1", func(t *testing.T) {
		b := NewBuffer()
		b.Print(0, "zero")
		expected := []string{"zero"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("negative line defaults to 1", func(t *testing.T) {
		b := NewBuffer()
		b.Print(-5, "negative")
		expected := []string{"negative"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("overwrite existing line", func(t *testing.T) {
		b := NewBuffer()
		b.Print(1, "first")
		b.Print(1, "second")
		expected := []string{"second"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("print multiple lines sequentially", func(t *testing.T) {
		b := NewBuffer()
		b.Print(1, "a")
		b.Print(2, "b")
		b.Print(3, "c")
		expected := []string{"a", "b", "c"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})
}

func TestBufferPrintNext(t *testing.T) {
	t.Run("sequential append", func(t *testing.T) {
		b := NewBuffer()
		line1 := b.PrintNext("first")
		line2 := b.PrintNext("second")
		line3 := b.PrintNext("third")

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
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("after print", func(t *testing.T) {
		b := NewBuffer()
		b.Print(3, "existing")
		line := b.PrintNext("appended")
		if line != 4 {
			t.Errorf("expected line 4, got %d", line)
		}
		expected := []string{"", "", "existing", "appended"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})
}

func TestBufferCoverAll(t *testing.T) {
	t.Run("single slice", func(t *testing.T) {
		b := NewBuffer()
		b.CoverAll([]string{"a", "b", "c"})
		expected := []string{"a", "b", "c"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("multiple slices", func(t *testing.T) {
		b := NewBuffer()
		b.CoverAll([]string{"a", "b"}, []string{"c", "d"})
		expected := []string{"a", "b", "c", "d"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("overwrite existing content", func(t *testing.T) {
		b := NewBuffer()
		b.Print(1, "old")
		b.CoverAll([]string{"new"})
		expected := []string{"new"}
		if !reflect.DeepEqual(b.Content(), expected) {
			t.Errorf("expected %v, got %v", expected, b.Content())
		}
	})

	t.Run("empty args clears content", func(t *testing.T) {
		b := NewBuffer()
		b.Print(1, "something")
		b.CoverAll()
		if len(b.Content()) != 0 {
			t.Errorf("expected empty content, got %v", b.Content())
		}
	})
}

func TestBufferContent(t *testing.T) {
	b := NewBuffer()
	b.Print(1, "a")
	b.Print(2, "b")

	content := b.Content()
	expected := []string{"a", "b"}
	if !reflect.DeepEqual(content, expected) {
		t.Errorf("expected %v, got %v", expected, content)
	}
}
