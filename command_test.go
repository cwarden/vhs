package main

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/vhs/parser"
)

func TestCommand(t *testing.T) {
	const numberOfCommands = 29
	if len(parser.CommandTypes) != numberOfCommands {
		t.Errorf("Expected %d commands, got %d", numberOfCommands, len(parser.CommandTypes))
	}

	const numberOfCommandFuncs = 29
	if len(CommandFuncs) != numberOfCommandFuncs {
		t.Errorf("Expected %d commands, got %d", numberOfCommandFuncs, len(CommandFuncs))
	}
}

func TestExecuteSetTheme(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		theme, err := getTheme("  ")
		requireNoErr(t, err)
		requireDefaultTheme(t, theme)
	})
	t.Run("named", func(t *testing.T) {
		theme, err := getTheme("Andromeda")
		requireNoErr(t, err)
		requireNotDefaultTheme(t, theme)
	})
	t.Run("json", func(t *testing.T) {
		theme, err := getTheme(`{"background": "#29283b"}`)
		requireNoErr(t, err)
		requireNotDefaultTheme(t, theme)
		if "#29283b" != theme.Background {
			t.Errorf("wrong background, expected %q, got %q", "#29283b", theme.Background)
		}
	})
	t.Run("suggestion", func(t *testing.T) {
		theme, err := getTheme("cattppuccin latt")
		requireEqualErr(t, err, "invalid `Set Theme \"cattppuccin latt\"`: did you mean \"Catppuccin Latte\"")
		requireDefaultTheme(t, theme)
	})
	t.Run("invalid json", func(t *testing.T) {
		theme, err := getTheme(`{"background`)
		requireErr(t, err)
		requireDefaultTheme(t, theme)
	})
	t.Run("unknown theme", func(t *testing.T) {
		theme, err := getTheme("foobar")
		requireErr(t, err)
		requireDefaultTheme(t, theme)
	})
}

func requireErr(tb testing.TB, err error) {
	tb.Helper()
	if err == nil {
		tb.Fatalf("expected an error, got nil")
	}
}

func requireEqualErr(tb testing.TB, err1 error, err2 string) {
	tb.Helper()
	if err1 == nil {
		tb.Fatalf("expected an error, got nil")
	}
	if err1.Error() != err2 {
		tb.Fatalf("errors do not match: %q != %q", err1.Error(), err2)
	}
}

func requireNoErr(tb testing.TB, err error) {
	tb.Helper()
	if err != nil {
		tb.Fatalf("expected no error, got: %v", err)
	}
}

func requireDefaultTheme(tb testing.TB, theme Theme) {
	tb.Helper()
	if !reflect.DeepEqual(DefaultTheme, theme) {
		tb.Fatalf("expected theme to be the default theme, got something else: %+v", theme)
	}
}

func requireNotDefaultTheme(tb testing.TB, theme Theme) {
	tb.Helper()
	if reflect.DeepEqual(DefaultTheme, theme) {
		tb.Fatalf("expected theme to be different from the default theme, got the default instead")
	}
}

func TestExecuteSetPlaybackSpeed(t *testing.T) {
	t.Run("sets_playback_speed_before_recording", func(t *testing.T) {
		v := New()
		cmd := parser.Command{
			Type:    "SET",
			Options: "PlaybackSpeed",
			Args:    "2.0",
		}

		err := ExecuteSetPlaybackSpeed(cmd, &v)
		requireNoErr(t, err)

		if v.Options.Video.PlaybackSpeed != 2.0 {
			t.Errorf("expected playback speed to be 2.0, got %f", v.Options.Video.PlaybackSpeed)
		}
		// Before recording (currentFrame == 0), no segments should be created
		if len(v.Options.Video.SpeedSegments) != 0 {
			t.Errorf("expected no segments before recording, got %d", len(v.Options.Video.SpeedSegments))
		}
	})

	t.Run("creates_segments_during_recording", func(t *testing.T) {
		v := New()
		v.Options.Video.PlaybackSpeed = 1.0

		// Simulate being in recording state by setting currentFrame
		v.currentFrame = 10

		cmd := parser.Command{
			Type:    "SET",
			Options: "PlaybackSpeed",
			Args:    "2.0",
		}

		err := ExecuteSetPlaybackSpeed(cmd, &v)
		requireNoErr(t, err)

		// Should have created 2 segments: one for initial speed (frames 1-10) and one for new speed (frames 10+)
		if len(v.Options.Video.SpeedSegments) != 2 {
			t.Errorf("expected 2 segments, got %d", len(v.Options.Video.SpeedSegments))
		}

		// First segment should be initial speed
		if v.Options.Video.SpeedSegments[0].StartFrame != 1 {
			t.Errorf("expected first segment start frame to be 1, got %d", v.Options.Video.SpeedSegments[0].StartFrame)
		}
		if v.Options.Video.SpeedSegments[0].PlaybackSpeed != 1.0 {
			t.Errorf("expected first segment speed to be 1.0, got %f", v.Options.Video.SpeedSegments[0].PlaybackSpeed)
		}

		// Second segment should be new speed
		if v.Options.Video.SpeedSegments[1].StartFrame != 10 {
			t.Errorf("expected second segment start frame to be 10, got %d", v.Options.Video.SpeedSegments[1].StartFrame)
		}
		if v.Options.Video.SpeedSegments[1].PlaybackSpeed != 2.0 {
			t.Errorf("expected second segment speed to be 2.0, got %f", v.Options.Video.SpeedSegments[1].PlaybackSpeed)
		}
	})

	t.Run("multiple_speed_changes", func(t *testing.T) {
		v := New()
		v.Options.Video.PlaybackSpeed = 1.0

		// First speed change at frame 10
		v.currentFrame = 10
		cmd := parser.Command{Args: "2.0"}
		err := ExecuteSetPlaybackSpeed(cmd, &v)
		requireNoErr(t, err)

		// Second speed change at frame 50
		v.currentFrame = 50
		cmd = parser.Command{Args: "0.5"}
		err = ExecuteSetPlaybackSpeed(cmd, &v)
		requireNoErr(t, err)

		// Should have 3 segments
		if len(v.Options.Video.SpeedSegments) != 3 {
			t.Errorf("expected 3 segments, got %d", len(v.Options.Video.SpeedSegments))
		}

		// Check segment end frames (set when next segment starts)
		if v.Options.Video.SpeedSegments[0].EndFrame != 10 {
			t.Errorf("expected first segment end frame to be 10, got %d", v.Options.Video.SpeedSegments[0].EndFrame)
		}
		if v.Options.Video.SpeedSegments[1].EndFrame != 50 {
			t.Errorf("expected second segment end frame to be 50, got %d", v.Options.Video.SpeedSegments[1].EndFrame)
		}
	})
}

func TestFinalizeSpeedSegments(t *testing.T) {
	t.Run("closes_last_segment", func(t *testing.T) {
		v := New()
		v.totalFrames = 100
		v.Options.Video.SpeedSegments = []SpeedSegment{
			{StartFrame: 1, EndFrame: 50, PlaybackSpeed: 1.0},
			{StartFrame: 50, EndFrame: 0, PlaybackSpeed: 2.0},
		}

		v.finalizeSpeedSegments()

		if v.Options.Video.SpeedSegments[1].EndFrame != 101 {
			t.Errorf("expected last segment end frame to be 101, got %d", v.Options.Video.SpeedSegments[1].EndFrame)
		}
	})

	t.Run("no_segments_no_change", func(t *testing.T) {
		v := New()
		v.totalFrames = 100

		v.finalizeSpeedSegments()

		if len(v.Options.Video.SpeedSegments) != 0 {
			t.Errorf("expected no segments, got %d", len(v.Options.Video.SpeedSegments))
		}
	})
}
