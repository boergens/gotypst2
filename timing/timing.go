// Package timing provides performance timing for Typst.
package timing

import (
	"encoding/json"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// goroutineCounter assigns unique IDs to goroutines (mirrors Rust's thread-local counter).
var goroutineCounter atomic.Uint64

func init() {
	goroutineCounter.Store(1)
}

// goroutineIDs caches the assigned ID for each goroutine.
var goroutineIDs sync.Map // map[uint64]uint64 (runtime goroutine ID -> our ID)

// enabled controls whether timing is active. Defaults to false.
var enabled atomic.Bool

// events stores all recorded timing events.
var events struct {
	mu   sync.Mutex
	list []event
}

// Enable enables the timer.
func Enable() {
	enabled.Store(true)
}

// Disable disables the timer.
func Disable() {
	enabled.Store(false)
}

// IsEnabled returns whether the timer is enabled.
func IsEnabled() bool {
	return enabled.Load()
}

// Clear clears all recorded events.
func Clear() {
	events.mu.Lock()
	events.list = events.list[:0]
	events.mu.Unlock()
}

// ExportJSON exports timing data as JSON in Chrome's tracing format.
//
// The source function is called for each non-zero span to get the source code
// location. It returns the file path and line number.
func ExportJSON(writer io.Writer, source func(span uint64) (file string, line uint32)) error {
	events.mu.Lock()
	snapshot := make([]event, len(events.list))
	copy(snapshot, events.list)
	events.mu.Unlock()

	if len(snapshot) == 0 {
		_, err := writer.Write([]byte("[]"))
		return err
	}

	enc := json.NewEncoder(writer)

	if _, err := writer.Write([]byte("[")); err != nil {
		return fmt.Errorf("failed to serialize events: %w", err)
	}

	for i, ev := range snapshot {
		var ph string
		switch ev.kind {
		case eventKindStart:
			ph = "B"
		case eventKindEnd:
			ph = "E"
		}

		entry := jsonEntry{
			Name: ev.name,
			Cat:  "typst",
			Ph:   ph,
			Ts:   ev.timestamp.microsSince(snapshot[0].timestamp),
			Pid:  1,
			Tid:  ev.threadID,
		}

		if ev.span != 0 && source != nil {
			file, line := source(ev.span)
			entry.Args = &jsonArgs{File: file, Line: line}
		}

		if i > 0 {
			if _, err := writer.Write([]byte(",")); err != nil {
				return fmt.Errorf("failed to serialize event: %w", err)
			}
		}

		if err := enc.Encode(entry); err != nil {
			return fmt.Errorf("failed to serialize event: %w", err)
		}
	}

	if _, err := writer.Write([]byte("]")); err != nil {
		return fmt.Errorf("failed to serialize events: %w", err)
	}

	return nil
}

// TimingScope records start/end events for a timed section of code.
// Use defer scope.End() to record the end event.
//
// A nil *TimingScope is safe to call End() on (no-op).
type TimingScope struct {
	Name     string
	Span     uint64
	ThreadID uint64
}

// NewScope creates a new timing scope if timing is enabled.
// Returns nil if timing is disabled.
//
// Usage:
//
//	scope := timing.NewScope("my operation")
//	defer scope.End()
func (TimingScope) New(name string) *TimingScope {
	return (TimingScope{}).WithSpan(name, 0)
}

// WithSpan creates a new timing scope with an optional span if timing is enabled.
// A span of 0 means no span. Returns nil if timing is disabled.
func (TimingScope) WithSpan(name string, span uint64) *TimingScope {
	if IsEnabled() {
		return newScopeImpl(name, span)
	}
	return nil
}

// End records the end event for this timing scope.
// Safe to call on a nil *TimingScope.
func (s *TimingScope) End() {
	if s == nil {
		return
	}
	ts := timestampNow()
	events.mu.Lock()
	events.list = append(events.list, event{
		kind:      eventKindEnd,
		timestamp: ts,
		name:      s.Name,
		span:      s.Span,
		threadID:  s.ThreadID,
	})
	events.mu.Unlock()
}

// newScopeImpl creates a scope without checking if timing is enabled.
func newScopeImpl(name string, span uint64) *TimingScope {
	tid := getThreadID()
	ts := timestampNow()
	events.mu.Lock()
	events.list = append(events.list, event{
		kind:      eventKindStart,
		timestamp: ts,
		name:      name,
		span:      span,
		threadID:  tid,
	})
	events.mu.Unlock()
	return &TimingScope{Name: name, Span: span, ThreadID: tid}
}

// event represents a recorded timing event.
type event struct {
	kind      eventKind
	timestamp timestamp
	name      string
	span      uint64
	threadID  uint64
}

// eventKind indicates whether an event marks the start or end of a scope.
type eventKind int

const (
	eventKindStart eventKind = iota
	eventKindEnd
)

// timestamp wraps time.Time for computing durations.
type timestamp struct {
	t time.Time
}

func timestampNow() timestamp {
	return timestamp{t: time.Now()}
}

// microsSince returns the elapsed time in microseconds since start.
func (ts timestamp) microsSince(start timestamp) float64 {
	d := ts.t.Sub(start.t)
	if d < 0 {
		d = 0
	}
	return float64(d.Nanoseconds()) / 1000.0
}

// getThreadID returns a stable unique ID for the current goroutine.
func getThreadID() uint64 {
	gid := goID()
	if val, ok := goroutineIDs.Load(gid); ok {
		return val.(uint64)
	}
	id := goroutineCounter.Add(1) - 1
	actual, _ := goroutineIDs.LoadOrStore(gid, id)
	return actual.(uint64)
}

// goID returns the current goroutine's ID from the runtime stack.
func goID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	s := string(buf[:n])
	// Format: "goroutine 123 [..."
	s = s[len("goroutine "):]
	s = s[:strings.IndexByte(s, ' ')]
	id, _ := strconv.ParseUint(s, 10, 64)
	return id
}

// jsonEntry is the Chrome tracing JSON format entry.
type jsonEntry struct {
	Name string    `json:"name"`
	Cat  string    `json:"cat"`
	Ph   string    `json:"ph"`
	Ts   float64   `json:"ts"`
	Pid  uint64    `json:"pid"`
	Tid  uint64    `json:"tid"`
	Args *jsonArgs `json:"args,omitempty"`
}

// jsonArgs holds optional source location info.
type jsonArgs struct {
	File string `json:"file"`
	Line uint32 `json:"line"`
}
