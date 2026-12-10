package castor

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
)

var (
	errSSEField = errors.New("castor: SSE event field contains a newline")
	errSSERetry = errors.New("castor: SSE retry must not be negative")
)

// SSEWriter writes a text/event-stream response.
//
// It is not safe for concurrent use.
type SSEWriter struct {
	w          http.ResponseWriter
	controller *http.ResponseController
	closed     bool
}

type EventOption func(ev *Event)

func WithID(id string) EventOption {
	return func(ev *Event) {
		ev.id = id
	}
}

func WithName(name string) EventOption {
	return func(ev *Event) {
		ev.name = name
	}
}

func WithRetry(val int) EventOption {
	return func(ev *Event) {
		ev.retry = val
	}
}

// Event is a Server-Sent Event. ID and Name are emitted when non-empty; Retry
// is the reconnection delay in milliseconds, emitted when positive, and must
// not be negative. Data is encoded as JSON.
type Event struct {
	id    string
	name  string
	data  string
	retry int
}

func NewEvent(data string, opts ...EventOption) Event {
	ev := Event{data: data}
	for _, fn := range opts {
		fn(&ev)
	}
	return ev
}

// SSE starts a Server-Sent Events response. Call it before writing the
// response.
func SSE(res http.ResponseWriter) *SSEWriter {
	header := res.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache")

	return &SSEWriter{
		w:          res,
		controller: http.NewResponseController(res),
	}
}

// Text sends a simple text event using the default "message" event type.
func (s *SSEWriter) Text(data string) error {
	if s.closed {
		return io.ErrClosedPipe
	}

	var body strings.Builder
	writeSSEData(&body, data)
	body.WriteByte('\n')
	return s.write(body.String())
}

// Event sends event metadata and data, with data encoded as JSON.
func (s *SSEWriter) Event(event Event) error {
	if s.closed {
		return io.ErrClosedPipe
	}
	if !validSSEField(event.id) || !validSSEField(event.name) {
		return errSSEField
	}
	if event.retry < 0 {
		return errSSERetry
	}

	data, err := json.Marshal(event.data)
	if err != nil {
		return err
	}

	var body strings.Builder
	eventId := strconv.Itoa(rand.N(199999999))
	if event.id != "" {
		eventId = event.id
	}

	fmt.Fprintf(&body, "id: %s\n", eventId)
	if event.name != "" {
		fmt.Fprintf(&body, "event: %s\n", event.name)
	}
	if event.retry > 0 {
		fmt.Fprintf(&body, "retry: %s\n", strconv.Itoa(event.retry))
	}
	writeSSEData(&body, string(data))
	return s.write(body.String())
}

// Close ends the response by writing an empty SSE event and flushing it.
func (s *SSEWriter) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true

	if _, err := io.WriteString(s.w, "\n\n"); err != nil {
		return err
	}
	return s.controller.Flush()
}

func (s *SSEWriter) write(body string) error {
	if _, err := io.WriteString(s.w, body); err != nil {
		return err
	}
	return s.controller.Flush()
}

func validSSEField(value string) bool {
	return !strings.ContainsAny(value, "\r\n")
}

func writeSSEData(body *strings.Builder, data string) {
	data = strings.ReplaceAll(data, "\r\n", "\n")
	data = strings.ReplaceAll(data, "\r", "\n")

	for line := range strings.SplitSeq(data, "\n") {
		body.WriteString("data: ")
		body.WriteString(line)
		body.WriteByte('\n')
	}
}
