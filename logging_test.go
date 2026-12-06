package main

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestInfoAndWarnGoToStdoutOnly(t *testing.T) {
	var out, errw bytes.Buffer
	l := slog.New(newSplitHandler(&out, &errw))
	l.Info("collected")
	l.Warn("no collectors")
	if !strings.Contains(out.String(), "collected") || !strings.Contains(out.String(), "no collectors") {
		t.Fatalf("stdout missing info/warn: %q", out.String())
	}
	if errw.Len() != 0 {
		t.Fatalf("stderr got info/warn: %q", errw.String())
	}
}

func TestErrorGoesToStderrOnly(t *testing.T) {
	var out, errw bytes.Buffer
	l := slog.New(newSplitHandler(&out, &errw))
	l.Error("collection failed", "err", "boom")
	if !strings.Contains(errw.String(), "collection failed") {
		t.Fatalf("stderr missing error: %q", errw.String())
	}
	if out.Len() != 0 {
		t.Fatalf("stdout got error: %q", out.String())
	}
}

func TestSplitHandlerKeepsAttrsAndGroups(t *testing.T) {
	var out, errw bytes.Buffer
	l := slog.New(newSplitHandler(&out, &errw)).With("collector", "podman").WithGroup("g")
	l.Info("x", "k", "v")
	s := out.String()
	if !strings.Contains(s, "collector=podman") || !strings.Contains(s, "g.k=v") {
		t.Fatalf("attrs/groups lost: %q", s)
	}
}
