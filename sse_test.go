package castor

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type sseTestUser struct {
	Name string `json:"name"`
}

func TestSSEHeadersAndText(t *testing.T) {
	rec := httptest.NewRecorder()
	stream := SSE(rec)

	for name, want := range map[string]string{
		"Content-Type":      "text/event-stream",
		"Cache-Control":     "no-cache",
		"X-Accel-Buffering": "no",
	} {
		if got := rec.Header().Get(name); got != want {
			t.Fatalf("%s = %q, want %q", name, got, want)
		}
	}

	if err := stream.Text("hello\nworld"); err != nil {
		t.Fatalf("Text: %v", err)
	}
	if got, want := rec.Body.String(), "data: hello\ndata: world\n\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if !rec.Flushed {
		t.Fatal("response was not flushed")
	}
}

func TestSSEEvent(t *testing.T) {
	rec := httptest.NewRecorder()
	stream := SSE(rec)

	ev := NewEvent("{\"name\": \"Ada\"}",
		WithID("42"),
		WithName("user.created"),
		WithRetry(2500),
	)

	if err := stream.Event(ev); err != nil {
		t.Fatalf("Event: %v", err)
	}

	want := `id: 42
event: user.created
retry: 2500
data: {"name":"Ada"}
`
	if got := rec.Body.String(); got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if !rec.Flushed {
		t.Fatal("response was not flushed")
	}
}

func TestSSEEventDefaults(t *testing.T) {
	rec := httptest.NewRecorder()
	stream := SSE(rec)

	if err := stream.Event(NewEvent("hello")); err != nil {
		t.Fatalf("Event: %v", err)
	}
	if got, want := rec.Body.String(), "data: \"hello\"\n\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
}

func TestSSEEventValidation(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		event func(*SSEWriter) error
	}{
		{
			name: "id newline",
			err:  errSSEField,
			event: func(s *SSEWriter) error {
				return s.Event(NewEvent("x", WithID("bad\nid")))
			},
		},
		{
			name: "name newline",
			err:  errSSEField,
			event: func(s *SSEWriter) error {
				return s.Event(NewEvent("x", WithName("bad\rname")))
			},
		},
		{
			name: "negative retry",
			err:  errSSERetry,
			event: func(s *SSEWriter) error {
				return s.Event(NewEvent("x", WithRetry(-1)))
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			err := test.event(SSE(rec))
			if err == nil {
				t.Fatal("expected error")
			}
			if test.err != nil && !errors.Is(err, test.err) {
				t.Fatalf("err = %v, want %v", err, test.err)
			}
			if rec.Body.Len() != 0 {
				t.Fatalf("body = %q, want empty", rec.Body.String())
			}
		})
	}
}

func TestSSEClose(t *testing.T) {
	rec := httptest.NewRecorder()
	stream := SSE(rec)

	if err := stream.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got, want := rec.Body.String(), "\n\n"; got != want {
		t.Fatalf("body = %q, want %q", got, want)
	}
	if !rec.Flushed {
		t.Fatal("response was not flushed")
	}
	if err := stream.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if err := stream.Text("after close"); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("Text after Close = %v, want io.ErrClosedPipe", err)
	}
}

func TestSSENoFlusher(t *testing.T) {
	w := &noFlushWriter{header: make(http.Header)}
	err := SSE(w).Text("hello")
	if err == nil {
		t.Fatal("expected flush error")
	}
}

type noFlushWriter struct {
	header http.Header
	body   strings.Builder
	status int
}

func (w *noFlushWriter) Header() http.Header {
	return w.header
}

func (w *noFlushWriter) WriteHeader(status int) {
	w.status = status
}

func (w *noFlushWriter) Write(body []byte) (int, error) {
	return w.body.Write(body)
}
