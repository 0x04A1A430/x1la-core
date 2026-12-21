package burst

import (
	"testing"
	"time"
)

func TestCreateResultPublishesProbeClockAndFailureDelay(t *testing.T) {
	now := time.Now()
	dead := NewHealthPingResult(3, time.Hour)
	dead.Put(rttFailed)
	live := NewHealthPingResult(3, time.Hour)
	live.Put(150 * time.Millisecond)
	live.Put(rttFailed)
	observer := &Observer{hp: &HealthPing{Results: map[string]*HealthPingRTTS{
		"dead": dead,
		"live": live,
	}}}
	results := observer.createResult()
	if len(results) != 2 {
		t.Fatalf("createResult returned %d statuses, want 2", len(results))
	}
	byTag := make(map[string]int, len(results))
	for i, result := range results {
		byTag[result.OutboundTag] = i
	}
	deadStatus := results[byTag["dead"]]
	if deadStatus.Alive {
		t.Fatal("dead outbound marked alive")
	}
	if deadStatus.Delay != 99999999 {
		t.Fatalf("dead outbound delay = %d, want 99999999", deadStatus.Delay)
	}
	if deadStatus.LastErrorReason == "" {
		t.Fatal("dead outbound has no last error reason")
	}
	if deadStatus.LastTryTime < now.Unix() || deadStatus.LastTryTime > time.Now().Unix() {
		t.Fatalf("dead last try time = %d, want current probe time", deadStatus.LastTryTime)
	}
	if deadStatus.LastSeenTime != 0 {
		t.Fatalf("dead last seen time = %d, want 0", deadStatus.LastSeenTime)
	}
	liveStatus := results[byTag["live"]]
	if !liveStatus.Alive {
		t.Fatal("live outbound marked dead")
	}
	if liveStatus.Delay != 150 {
		t.Fatalf("live outbound delay = %d, want 150", liveStatus.Delay)
	}
	if liveStatus.LastTryTime < now.Unix() || liveStatus.LastSeenTime < now.Unix() {
		t.Fatalf("live timestamps = try %d seen %d, want current probe time", liveStatus.LastTryTime, liveStatus.LastSeenTime)
	}
}
