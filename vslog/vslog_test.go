package vslog

import "testing"

// The lines are the shapes a client-main.log writes, dates and all.
func TestParseLineReadsTheHeaderAndLeavesTheLevelWordAlone(t *testing.T) {
	got, ok := ParseLine("30.11.2025 18:29:40 [Notification] Game Version: v1.21.5 (Stable)\r")
	if !ok || got != (Line{Time: "18:29:40", Level: "Notification", Message: "Game Version: v1.21.5 (Stable)"}) {
		t.Fatalf("line = %+v, %v", got, ok)
	}
	if _, ok := ParseLine("   at ImmersiveLight.ImmersiveLightModSystem.Start()"); ok {
		t.Fatal("a stack trace line parsed as a log line")
	}
}

func TestParseLineStripsTrailingNewlines(t *testing.T) {
	want := Line{Time: "18:29:40", Level: "Notification", Message: "Game Version: v1.21.5 (Stable)"}
	for _, end := range []string{"", "\n", "\r", "\r\n"} {
		got, ok := ParseLine("30.11.2025 18:29:40 [Notification] Game Version: v1.21.5 (Stable)" + end)
		if !ok || got != want {
			t.Fatalf("end %q: line = %+v, %v", end, got, ok)
		}
	}
}

func TestGameVersionReadsTheVersionTheGameLogsAtStart(t *testing.T) {
	line, ok := ParseLine("30.11.2025 18:29:40 [Notification] Game Version: v1.21.5 (Stable)")
	if !ok || GameVersion(line.Message) != "1.21.5" {
		t.Fatalf("line %+v: version %q", line, GameVersion(line.Message))
	}
	if GameVersion("Game Version: v1.22.0-rc.4 (Unstable)") != "1.22.0-rc.4" {
		t.Fatalf("rc version %q", GameVersion("Game Version: v1.22.0-rc.4 (Unstable)"))
	}
	if GameVersion("Client logger started.") != "" {
		t.Fatal("a line naming no version gave one")
	}
}

func TestFirstExceptionSkipsToTheThrowingLine(t *testing.T) {
	lines := []string{
		"", "System.NullReferenceException: Object reference not set to an instance of an object.",
		"   at ImmersiveLight.ImmersiveLightModSystem.Start()",
	}
	if got := FirstException(lines); got != "System.NullReferenceException: Object reference not set to an instance of an object." {
		t.Fatalf("exception = %q", got)
	}
	if got := FirstException(nil); got != "threw an exception" {
		t.Fatalf("empty log = %q", got)
	}
}

// The game logs a thrown exception as its own entry, headed by the mod's id.
func TestFirstExceptionReadsALoggedExceptionAndSkipsAnUnrelatedEntry(t *testing.T) {
	logged := []string{"1.1.2026 10:00:00 [Error] [mymod] Exception: Object reference not set", "   at MyMod.Start()"}
	if got := FirstException(logged); got != "Exception: Object reference not set" {
		t.Fatalf("logged exception = %q", got)
	}
	unrelated := []string{"1.1.2026 10:00:00 [Error] [mymod] Could not resolve some dependencies:"}
	if got := FirstException(unrelated); got != "threw an exception" {
		t.Fatalf("unrelated entry = %q", got)
	}
}

// The game writes CRLF on Windows, and a dependency it found missing has no version.
func TestFailureAndDependencyLinesTakeCRLFAndAVersionlessDependency(t *testing.T) {
	f := FailureLine.FindStringSubmatch("1.1.2026 10:00:00 [Error] [mymod] Could not resolve some dependencies:\r")
	if f == nil || f[1] != "Error" || f[2] != "mymod" || f[3] != "Could not resolve some dependencies:" {
		t.Fatalf("failure line = %q", f)
	}
	d := DependencyLine.FindStringSubmatch("    vsimgui - Missing\r")
	if d == nil || d[1] != "vsimgui" || d[2] != "" || d[3] != "Missing" {
		t.Fatalf("versionless dependency = %q", d)
	}
	d = DependencyLine.FindStringSubmatch("    carryon@1.14.3 - Missing\r")
	if d == nil || d[1] != "carryon" || d[2] != "1.14.3" || d[3] != "Missing" {
		t.Fatalf("versioned dependency = %q", d)
	}
}
