package memlog

import (
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
)

var defaultLog atomic.Pointer[MemoryLog]

type logEntry struct {
	seq  uint64
	line string
}

type ringBuffer struct {
	items    []logEntry
	maxItems int
	start    int
	count    int
}

func newRingBuffer(maxItems int) *ringBuffer {
	return &ringBuffer{
		items:    make([]logEntry, maxItems),
		maxItems: maxItems,
	}
}

func (rb *ringBuffer) add(entry logEntry) {
	if rb.count < rb.maxItems {
		idx := (rb.start + rb.count) % rb.maxItems
		rb.items[idx] = entry
		rb.count++
		return
	}
	rb.items[rb.start] = entry
	rb.start = (rb.start + 1) % rb.maxItems
}

func (rb *ringBuffer) entries() []logEntry {
	result := make([]logEntry, rb.count)
	for i := 0; i < rb.count; i++ {
		result[i] = rb.items[(rb.start+i)%rb.maxItems]
	}
	return result
}

// MemoryLog is a thread-safe io.Writer that retains at most maxPerLevel log lines for each log level.
type MemoryLog struct {
	mu          sync.RWMutex
	buffers     map[string]*ringBuffer
	maxPerLevel int
	seq         uint64
	partial     string
}

func New(maxPerLevel int) *MemoryLog {
	if maxPerLevel <= 0 {
		maxPerLevel = 50
	}
	return &MemoryLog{
		buffers:     make(map[string]*ringBuffer),
		maxPerLevel: maxPerLevel,
	}
}

func SetDefault(m *MemoryLog) {
	defaultLog.Store(m)
}

func Default() *MemoryLog {
	return defaultLog.Load()
}

func (m *MemoryLog) Write(p []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	data := m.partial + string(p)
	lines := strings.Split(data, "\n")
	m.partial = lines[len(lines)-1]

	for _, line := range lines[:len(lines)-1] {
		line = strings.TrimRight(line, "\r")
		if line != "" {
			m.add(line)
		}
	}

	return len(p), nil
}

func (m *MemoryLog) add(line string) {
	level := extractLevel(line)
	rb, ok := m.buffers[level]
	if !ok {
		rb = newRingBuffer(m.maxPerLevel)
		m.buffers[level] = rb
	}
	m.seq++
	rb.add(logEntry{seq: m.seq, line: line})
}

func extractLevel(line string) string {
	var meta struct {
		Level string `json:"level"`
	}
	if err := json.Unmarshal([]byte(line), &meta); err == nil && meta.Level != "" {
		return strings.ToUpper(meta.Level)
	}
	return "INFO"
}

// Items returns all retained log entries across all levels in chronological order (oldest to newest).
func (m *MemoryLog) Items() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := 0
	for _, rb := range m.buffers {
		total += rb.count
	}

	merged := make([]logEntry, 0, total)
	for _, rb := range m.buffers {
		merged = append(merged, rb.entries()...)
	}

	sort.Slice(merged, func(i, j int) bool {
		return merged[i].seq < merged[j].seq
	})

	result := make([]string, len(merged))
	for i, entry := range merged {
		result[i] = entry.line
	}
	return result
}

// ItemsByLevel returns retained log entries for a single level in chronological order.
func (m *MemoryLog) ItemsByLevel(level string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	rb, ok := m.buffers[strings.ToUpper(level)]
	if !ok {
		return []string{}
	}

	entries := rb.entries()
	result := make([]string, len(entries))
	for i, entry := range entries {
		result[i] = entry.line
	}
	return result
}

func (m *MemoryLog) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	total := 0
	for _, rb := range m.buffers {
		total += rb.count
	}
	return total
}

func (m *MemoryLog) Counts() map[string]int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	counts := make(map[string]int, len(m.buffers))
	for level, rb := range m.buffers {
		counts[level] = rb.count
	}
	return counts
}

func (m *MemoryLog) MaxPerLevel() int {
	return m.maxPerLevel
}

func (m *MemoryLog) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.buffers = make(map[string]*ringBuffer)
	m.partial = ""
}
