package spectator

import (
	"fmt"
	"github.com/Netflix/spectator-go/v2/spectator/logger"
	"github.com/Netflix/spectator-go/v2/spectator/writer"
	"strings"
	"testing"
	"time"
)

func NewTestRegistry(t *testing.T) Registry {
	clearEnvTags(t)
	config, _ := NewConfig("memory", nil, logger.NewDefaultLogger())
	r, _ := NewRegistry(config)
	return r
}

func NewTestRegistryWithCommonTags(t *testing.T) Registry {
	clearEnvTags(t)
	config, _ := NewConfig("memory", map[string]string{"extra-tag": "foo"}, logger.NewDefaultLogger())
	r, _ := NewRegistry(config)
	return r
}

func TestRegistryWithMemoryWriter_AgeGauge(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	ageGauge := r.AgeGauge("test_age_gauge", nil)
	ageGauge.Set(100)

	expected := "A:test_age_gauge:100"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_AgeGaugeWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	ageGauge := r.AgeGaugeWithId(r.NewId("test_age_gauge", nil))
	ageGauge.Set(100)

	expected := "A:test_age_gauge,extra-tag=foo:100"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_Counter(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.Counter("test_counter", nil)
	counter.Increment()

	expected := "c:test_counter:1"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_CounterWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.CounterWithId(r.NewId("test_counter", nil))
	counter.Increment()

	expected := "c:test_counter,extra-tag=foo:1"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

// TestRegistryWithMemoryWriter_CounterCommonTags guards against the name+tags
// registry path dropping extraCommonTags (which the *WithId tests cover but the
// name+tags tests, using a registry without common tags, did not).
func TestRegistryWithMemoryWriter_CounterCommonTags(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	r.Counter("test_counter", nil).Increment()

	expected := "c:test_counter,extra-tag=foo:1"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%v'", expected, mw.Lines())
	}
}

// TestRegistryWithMemoryWriter_CounterCommonTagsMerge verifies caller tags and
// common tags are merged on the name+tags path, with common tags winning on a
// key collision (matching the WithId/NewId behavior).
func TestRegistryWithMemoryWriter_CounterCommonTagsMerge(t *testing.T) {
	config, _ := NewConfig("memory", map[string]string{"extra-tag": "common", "region": "us-east-1"}, logger.NewDefaultLogger())
	r, _ := NewRegistry(config)
	mw := r.GetWriter().(*writer.MemoryWriter)

	// "extra-tag" collides with a common tag (common wins); "app" is caller-only.
	r.Counter("test_counter", map[string]string{"app": "foo", "extra-tag": "caller"}).Increment()

	if len(mw.Lines()) != 1 {
		t.Fatalf("expected 1 line, got %v", mw.Lines())
	}
	got := mw.Lines()[0]
	for _, want := range []string{"c:test_counter", ",app=foo", ",extra-tag=common", ",region=us-east-1", ":1"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q missing %q", got, want)
		}
	}
	if strings.Contains(got, "extra-tag=caller") {
		t.Errorf("common tag should win over caller tag, got %q", got)
	}
}

func TestRegistryWithMemoryWriter_DistinctCountSketch(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	sketch := r.DistinctCountSketch("test_distinctcountsketch", nil)
	sketch.RecordString("a")

	// "a" hashes to 15154266338359012955 (see the meter test vectors).
	expected := "s:test_distinctcountsketch:15154266338359012955"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%v'", expected, mw.Lines())
	}
}

func TestRegistryWithMemoryWriter_DistinctCountSketchCommonTags(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	r.DistinctCountSketch("test_distinctcountsketch", nil).RecordString("a")

	expected := "s:test_distinctcountsketch,extra-tag=foo:15154266338359012955"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%v'", expected, mw.Lines())
	}
}

func TestRegistryWithMemoryWriter_DistinctCountSketchWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	sketch := r.DistinctCountSketchWithId(r.NewId("test_distinctcountsketch", nil))
	sketch.RecordString("a")

	expected := "s:test_distinctcountsketch,extra-tag=foo:15154266338359012955"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%v'", expected, mw.Lines())
	}
}

func TestRegistryWithMemoryWriter_DistributionSummary(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	distSummary := r.DistributionSummary("test_distributionsummary", nil)
	distSummary.Record(300)

	expected := "d:test_distributionsummary:300"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_DistributionSummaryWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	distSummary := r.DistributionSummaryWithId(r.NewId("test_distributionsummary", nil))
	distSummary.Record(300)

	expected := "d:test_distributionsummary,extra-tag=foo:300"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_Gauge(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	gauge := r.Gauge("test_gauge", nil)
	gauge.Set(100)

	expected := "g:test_gauge:100.000000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_GaugeWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	gauge := r.GaugeWithId(r.NewId("test_gauge", nil))
	gauge.Set(100)

	expected := "g:test_gauge,extra-tag=foo:100.000000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_GaugeWithTTL(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	ttl := 60 * time.Second
	gauge := r.GaugeWithTTL("test_gauge_ttl", nil, ttl)
	gauge.Set(100.1)

	expected := fmt.Sprintf("g,%d:test_gauge_ttl:100.100000", int(ttl.Seconds()))
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_GaugeWithIdWithTTL(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	ttl := 60 * time.Second
	gauge := r.GaugeWithIdWithTTL(r.NewId("test_gauge_ttl", nil), ttl)
	gauge.Set(100.1)

	expected := fmt.Sprintf("g,%d:test_gauge_ttl,extra-tag=foo:100.100000", int(ttl.Seconds()))
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MaxGauge(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	maxGauge := r.MaxGauge("test_maxgauge", nil)
	maxGauge.Set(200)

	expected := "m:test_maxgauge:200.000000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MaxGaugeWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	maxGauge := r.MaxGaugeWithId(r.NewId("test_maxgauge", nil))
	maxGauge.Set(200)

	expected := "m:test_maxgauge,extra-tag=foo:200.000000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MonotonicCounter(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.MonotonicCounter("test_monotonic_counter", nil)
	counter.Set(1)
	expected := "C:test_monotonic_counter:1.000000"

	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MonotonicCounterWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.MonotonicCounterWithId(r.NewId("test_monotonic_counter", nil))
	counter.Set(1)

	expected := "C:test_monotonic_counter,extra-tag=foo:1.000000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MonotonicCounterUint(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.MonotonicCounterUint("test_monotonic_counter_uint", nil)
	counter.Set(1)

	expected := "U:test_monotonic_counter_uint:1"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_MonotonicCounterUintWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	counter := r.MonotonicCounterUintWithId(r.NewId("test_monotonic_counter_uint", nil))
	counter.Set(1)

	expected := "U:test_monotonic_counter_uint,extra-tag=foo:1"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_PercentileDistributionSummary(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	percentileDistSummary := r.PercentileDistributionSummary("test_percentiledistributionsummary", nil)
	percentileDistSummary.Record(400)

	expected := "D:test_percentiledistributionsummary:400"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_PercentileDistributionSummaryWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	percentileDistSummary := r.PercentileDistributionSummaryWithId(r.NewId("test_percentiledistributionsummary", nil))
	percentileDistSummary.Record(400)

	expected := "D:test_percentiledistributionsummary,extra-tag=foo:400"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_PercentileTimer(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	percentileTimer := r.PercentileTimer("test_percentiletimer", nil)
	percentileTimer.Record(500 * time.Millisecond)

	expected := "T:test_percentiletimer:0.500000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_PercentileTimerWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	percentileTimer := r.PercentileTimerWithId(r.NewId("test_percentiletimer", nil))
	percentileTimer.Record(500 * time.Millisecond)

	expected := "T:test_percentiletimer,extra-tag=foo:0.500000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_Timer(t *testing.T) {
	r := NewTestRegistry(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	timer := r.Timer("test_timer", nil)
	timer.Record(100 * time.Millisecond)

	expected := "t:test_timer:0.100000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestRegistryWithMemoryWriter_TimerWithId(t *testing.T) {
	r := NewTestRegistryWithCommonTags(t)
	mw := r.GetWriter().(*writer.MemoryWriter)

	timer := r.TimerWithId(r.NewId("test_timer", nil))
	timer.Record(100 * time.Millisecond)

	expected := "t:test_timer,extra-tag=foo:0.100000"
	if len(mw.Lines()) != 1 || mw.Lines()[0] != expected {
		t.Errorf("Expected '%s', got '%s'", expected, mw.Lines()[0])
	}
}

func TestNewRegistryWithEmptyConfig(t *testing.T) {
	_, err := NewRegistry(&Config{})

	if err != nil {
		t.Errorf("Registry should not return an error for empty config, got '%v'", err)
	}
}

func TestNewRegistryWithNilConfig(t *testing.T) {
	_, err := NewRegistry(nil)

	if err == nil {
		t.Errorf("Registry should return an error for nil config, got nil")
	}
}

// A zero flushInterval must not crash the LowLatencyBuffer's flush goroutine
// (time.NewTicker panics on a non-positive interval) or spin the LineBuffer's
// flush timer.
func TestNewRegistry_ZeroFlushIntervalWithBuffers(t *testing.T) {
	for _, bufferSize := range []int{1024, 200000} {
		config, err := NewConfigWithBuffer("udp", nil, nil, bufferSize, 0)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		r, err := NewRegistry(config)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		r.Counter("test", nil).Increment()
		r.Close()
	}
}
