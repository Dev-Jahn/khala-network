package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestAgyHarnessRegistrationAndListener(t *testing.T) {
	f := newNotifierFixture(t)
	t.Setenv("KHALA_HOME", f.home)
	t.Setenv("KHALA_RUNTIME_ROOT", f.runtime)
	pid := strconv.Itoa(os.Getpid())

	// Native agy harness registers cleanly as a socketless hook-driven session.
	args := []string{
		"--identity", "agy-dev",
		"--instance", "agy-inst-1",
		"--session-id", "conv-agy-1",
		"--harness", "agy",
		"--kind", "worker",
		"--pid", pid,
		"--caller-pid", pid,
		"--cc-version", "cli-1.6.3",
	}
	if err := registerForTest(t, args...); err != nil {
		t.Fatalf("agy register failed: %v", err)
	}

	// Rejects Claude socket and explicit doorbell opt-in.
	if err := registerForTest(t, append(append([]string{}, args...), "--socket", "/tmp/fake.sock")...); err == nil || !strings.Contains(err.Error(), "not a Claude socket") {
		t.Fatalf("expected socket rejection, got %v", err)
	}
	if err := registerForTest(t, append(append([]string{}, args...), "--receive-opt-in")...); err == nil || !strings.Contains(err.Error(), "cannot opt in to doorbells") {
		t.Fatalf("expected receive-opt-in rejection, got %v", err)
	}

	// Listener & conduit verification map agy cleanly with no log spam.
	reg := withHarness(t, f.addRegistration("agy-ear", "agy-ear-1", "interactive", false, time.Now(), 1), "agy")
	reg.SocketPath = ""
	reg.CCVersion = "cli-1.6.3"
	resolved, verified, reason := f.notifier.verifyRegistration(reg, nil)
	if verified {
		t.Fatalf("expected agy registration not to be doorbell-verified")
	}
	if got := loggedReason(resolved, reason); got != "" {
		t.Fatalf("expected silent loggedReason for agy, got %q", got)
	}
	f.notifier.verificationReasons = map[string]string{resolved.InstanceID: reason}
	f.writeLease("agy-ear", &resolved, "owned", 1)
	lease := readLeaseForTest(t, filepath.Join(f.runtime, "identities", "agy-ear.lease"))
	row, err := f.notifier.buildListenerIdentityBase("agy-ear", []sessionRegistration{resolved}, lease)
	if err != nil {
		t.Fatalf("buildListenerIdentityBase failed: %v", err)
	}
	if row.Listening || row.Reason != "hooks" || row.CCVersion != "agy:cli-1.6.3" {
		t.Fatalf("unexpected agy listener row: %+v", row)
	}
}
