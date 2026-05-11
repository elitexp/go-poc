package debug

import (
	"strings"
	"testing"
)

func TestDDPanicsWithRenderableHTML(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("expected DD to panic")
		}

		html, ok := ExtractHTML(recovered)
		if !ok {
			t.Fatal("expected panic payload to be a dd dump")
		}

		if !strings.Contains(html, "Dump and Die") {
			t.Fatal("expected rendered HTML page to include dump heading")
		}

		if !strings.Contains(html, "foo") {
			t.Fatal("expected dumped payload to be present in HTML")
		}
	}()

	DD(map[string]any{"foo": "bar"})
}

func TestDDWithSkipKeepsCallerContext(t *testing.T) {
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatal("expected DDWithSkip to panic")
		}

		html, ok := ExtractHTML(recovered)
		if !ok {
			t.Fatal("expected panic payload to be a dd dump")
		}

		if !strings.Contains(html, "wrapped") {
			t.Fatal("expected wrapped payload to be present in HTML")
		}
	}()

	ddFromWrapper("wrapped")
}

func ddFromWrapper(value any) {
	DDWithSkip(1, value)
}
