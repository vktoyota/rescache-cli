package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunSetGet(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	code := run([]string{"--dir", dir, "--ttl", "5m", "--key", "dns/a", "--op", "set"}, strings.NewReader(`{"answer":"1.2.3.4"}`), &out, &errOut)
	if code != 0 {
		t.Fatalf("set code = %d stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "stored dns/a") {
		t.Fatalf("set output = %q", out.String())
	}
	out.Reset()
	errOut.Reset()
	code = run([]string{"--dir", dir, "--ttl", "5m", "--key", "dns/a", "--op", "get"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("get code = %d stderr = %s", code, errOut.String())
	}
	if got := strings.TrimSpace(out.String()); got != `{"answer":"1.2.3.4"}` {
		t.Fatalf("get output = %q", got)
	}
}

func TestRunMiss(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--dir", t.TempDir(), "--key", "dns/missing", "--op", "get"}, strings.NewReader(""), &out, &errOut)
	if code != 1 {
		t.Fatalf("code = %d", code)
	}
	if !strings.Contains(errOut.String(), "miss") {
		t.Fatalf("stderr = %q", errOut.String())
	}
}

func TestRunBadOp(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--dir", t.TempDir(), "--op", "nope"}, strings.NewReader(""), &out, &errOut)
	if code != 2 {
		t.Fatalf("code = %d", code)
	}
}

func TestRunPrune(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--dir", t.TempDir(), "--op", "prune"}, strings.NewReader(""), &out, &errOut)
	if code != 0 {
		t.Fatalf("code = %d stderr = %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "removed 0 entries") {
		t.Fatalf("output = %q", out.String())
	}
}
