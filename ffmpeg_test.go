package main

import (
	"strings"
	"testing"
)

func TestNewVideoFilterBuilder(t *testing.T) {
	style := DefaultStyleOptions()

	t.Run("single_speed_uses_original_filter", func(t *testing.T) {
		opts := VideoOptions{
			Framerate:     50,
			PlaybackSpeed: 2.0,
			Style:         style,
			SpeedSegments: nil,
		}

		builder := NewVideoFilterBuilder(&opts)
		filter := builder.filterComplex.String()

		// Should use the simple setpts filter with single speed
		if !strings.Contains(filter, "setpts=PTS/2.0") {
			t.Errorf("expected single speed filter to contain setpts=PTS/2.0, got: %s", filter)
		}
		// Should NOT use trim/concat
		if strings.Contains(filter, "trim=") {
			t.Errorf("expected single speed filter to NOT contain trim, got: %s", filter)
		}
	})

	t.Run("multiple_speeds_uses_segment_filter", func(t *testing.T) {
		opts := VideoOptions{
			Framerate:     50,
			PlaybackSpeed: 2.0,
			Style:         style,
			SpeedSegments: []SpeedSegment{
				{StartFrame: 1, EndFrame: 51, PlaybackSpeed: 1.0},
				{StartFrame: 51, EndFrame: 101, PlaybackSpeed: 2.0},
			},
		}

		builder := NewVideoFilterBuilder(&opts)
		filter := builder.filterComplex.String()

		// Should use split filter to create copies of the stream
		if !strings.Contains(filter, "split=2") {
			t.Errorf("expected multi-speed filter to contain split=2, got: %s", filter)
		}
		// Should use trim filter for each segment
		if !strings.Contains(filter, "trim=") {
			t.Errorf("expected multi-speed filter to contain trim, got: %s", filter)
		}
		// Should use concat
		if !strings.Contains(filter, "concat=n=2") {
			t.Errorf("expected multi-speed filter to contain concat=n=2, got: %s", filter)
		}
		// Should have both speed values
		if !strings.Contains(filter, "setpts=PTS/1.0") {
			t.Errorf("expected filter to contain setpts=PTS/1.0, got: %s", filter)
		}
		if !strings.Contains(filter, "setpts=PTS/2.0") {
			t.Errorf("expected filter to contain setpts=PTS/2.0, got: %s", filter)
		}
	})

	t.Run("three_segments", func(t *testing.T) {
		opts := VideoOptions{
			Framerate:     50,
			PlaybackSpeed: 0.5,
			Style:         style,
			SpeedSegments: []SpeedSegment{
				{StartFrame: 1, EndFrame: 51, PlaybackSpeed: 1.0},
				{StartFrame: 51, EndFrame: 101, PlaybackSpeed: 2.0},
				{StartFrame: 101, EndFrame: 151, PlaybackSpeed: 0.5},
			},
		}

		builder := NewVideoFilterBuilder(&opts)
		filter := builder.filterComplex.String()

		// Should use split with 3 outputs
		if !strings.Contains(filter, "split=3") {
			t.Errorf("expected filter to contain split=3, got: %s", filter)
		}
		// Should use concat with 3 segments
		if !strings.Contains(filter, "concat=n=3") {
			t.Errorf("expected filter to contain concat=n=3, got: %s", filter)
		}
		// Should have segment names
		if !strings.Contains(filter, "[seg0]") {
			t.Errorf("expected filter to contain [seg0], got: %s", filter)
		}
		if !strings.Contains(filter, "[seg1]") {
			t.Errorf("expected filter to contain [seg1], got: %s", filter)
		}
		if !strings.Contains(filter, "[seg2]") {
			t.Errorf("expected filter to contain [seg2], got: %s", filter)
		}
	})
}
