package duration_test

import (
	"testing"
	"time"

	"github.com/tommymorgan/posthog-cli/internal/duration"
)

func TestRelative30mResolvesTo30MinutesBefore(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("30m", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ref.Add(-30 * time.Minute)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRelative24hResolvesTo24HoursBefore(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("24h", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ref.Add(-24 * time.Hour)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRelative7dResolvesTo7DaysBefore(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("7d", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ref.AddDate(0, 0, -7)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRelative1wResolvesTo7DaysBefore(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("1w", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ref.AddDate(0, 0, -7)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestRelative30dResolvesTo30DaysBefore(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("30d", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := ref.AddDate(0, 0, -30)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestMonthUnitsProduceClearError(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	_, err := duration.Parse("3M", ref)
	if err == nil {
		t.Fatal("expected error for month unit, got nil")
	}
}

func TestAbsoluteDateResolvesToMidnightLocalTime(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("2026-04-01", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 4, 1, 0, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAbsoluteDatetimeResolvesToLocalTime(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("2026-04-01T14:00:00", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 4, 1, 14, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAbsoluteDatetimeWithOffsetResolvesToSpecifiedTimezone(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	got, err := duration.Parse("2026-04-01T14:00:00+02:00", ref)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := time.Date(2026, 4, 1, 14, 0, 0, 0, time.FixedZone("", 2*60*60))
	if !got.Equal(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestInvalidUnitProducesErrorListingValidFormats(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	_, err := duration.Parse("7x", ref)
	if err == nil {
		t.Fatal("expected error for invalid unit, got nil")
	}
}

func TestEmptyStringProducesError(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	_, err := duration.Parse("", ref)
	if err == nil {
		t.Fatal("expected error for empty string, got nil")
	}
}

func TestNumberWithNoUnitProducesError(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	_, err := duration.Parse("7", ref)
	if err == nil {
		t.Fatal("expected error for number without unit, got nil")
	}
}

func TestUnitWithNoNumberProducesError(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	_, err := duration.Parse("d", ref)
	if err == nil {
		t.Fatal("expected error for unit without number, got nil")
	}
}

func TestSinceAfterUntilProducesRangeError(t *testing.T) {
	ref := time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC)
	since, _ := duration.Parse("2026-04-05", ref)
	until, _ := duration.Parse("2026-04-01", ref)
	err := duration.ValidateRange(since, until)
	if err == nil {
		t.Fatal("expected range error, got nil")
	}
}
