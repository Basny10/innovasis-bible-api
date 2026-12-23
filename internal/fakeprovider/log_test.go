package fakeprovider

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// TestLogRequests (docs/topics/plan.md §16.3): one line per request, with the
// method, the path and the status. Neither the query nor the body ever
// appears.
func TestLogRequests(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	h := LogRequests(NewHandler(Options{}), slog.New(slog.NewTextHandler(&buf, nil)))
	get(t, h, "/api/read/nvi/juan/15/16")
	get(t, h, sbPath("spa-NVI:John", "15:16-17"))
	get(t, h, sbPath("spa-NVI:John", "22:1-1")) // Juan has 21 chapters
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{
		"method=GET path=/api/read/nvi/juan/15/16 status=200",
		"method=GET path=/api/books/spa-NVI:John/verses/15:16-17 status=200",
		"method=GET path=/api/books/spa-NVI:John/verses/22:1-1 status=404",
	}
	if len(lines) != len(want) {
		t.Fatalf("lines = %d, want %d: %s", len(lines), len(want), buf.String())
	}
	for i, w := range want {
		if !strings.HasSuffix(lines[i], `msg="fake request" `+w) {
			t.Errorf("line %d = %s, want %s", i, lines[i], w)
		}
	}
	for _, deny := range []string{"?", "version=", "texto de prueba", "cleanText", "type", "title"} {
		if strings.Contains(buf.String(), deny) {
			t.Errorf("the log contains %q: %s", deny, buf.String())
		}
	}
}
