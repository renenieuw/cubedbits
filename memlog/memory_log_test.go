package memlog

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestMemoryLogMaxPerLevel(t *testing.T) {
	const maxPerLevel = 50
	mem := New(maxPerLevel)
	logger := slog.New(slog.NewJSONHandler(mem, &slog.HandlerOptions{Level: slog.LevelDebug}))

	// Log 10 warnings and 60 errors first, then flood with 75 debug and 75 info messages.
	for i := 1; i <= 10; i++ {
		logger.Warn(fmt.Sprintf("warn-%d", i))
	}
	for i := 1; i <= 60; i++ {
		logger.Error(fmt.Sprintf("error-%d", i))
	}
	for i := 1; i <= 75; i++ {
		logger.Debug(fmt.Sprintf("debug-%d", i))
	}
	for i := 1; i <= 75; i++ {
		logger.Info(fmt.Sprintf("info-%d", i))
	}

	expectedTotal := 10 + 50 + 50 + 50
	if got := mem.Len(); got != expectedTotal {
		t.Fatalf("expected %d total items, got %d", expectedTotal, got)
	}

	counts := mem.Counts()
	if counts["WARN"] != 10 || counts["ERROR"] != 50 || counts["DEBUG"] != 50 || counts["INFO"] != 50 {
		t.Fatalf("unexpected per-level counts: %+v", counts)
	}

	warns := mem.ItemsByLevel("WARN")
	if !strings.Contains(warns[0], `"msg":"warn-1"`) || !strings.Contains(warns[9], `"msg":"warn-10"`) {
		t.Errorf("warn logs should not be evicted by debug/info floods: first=%s last=%s", warns[0], warns[9])
	}

	errors := mem.ItemsByLevel("ERROR")
	if !strings.Contains(errors[0], `"msg":"error-11"`) || !strings.Contains(errors[49], `"msg":"error-60"`) {
		t.Errorf("unexpected error range: first=%s last=%s", errors[0], errors[49])
	}

	debugs := mem.ItemsByLevel("DEBUG")
	if !strings.Contains(debugs[0], `"msg":"debug-26"`) || !strings.Contains(debugs[49], `"msg":"debug-75"`) {
		t.Errorf("unexpected debug range: first=%s last=%s", debugs[0], debugs[49])
	}

	// Merged items should preserve global insertion order: warns -> errors -> debugs -> infos.
	all := mem.Items()
	if !strings.Contains(all[0], `"msg":"warn-1"`) || !strings.Contains(all[len(all)-1], `"msg":"info-75"`) {
		t.Errorf("unexpected global chronological order: first=%s last=%s", all[0], all[len(all)-1])
	}

	mem.Clear()
	if mem.Len() != 0 {
		t.Fatalf("expected 0 items after Clear, got %d", mem.Len())
	}
}
