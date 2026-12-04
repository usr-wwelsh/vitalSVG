package main

import (
	"os"
	"path/filepath"
	"testing"
)

func loadWith(t *testing.T, yaml string) Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if yaml != "" {
		if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestDockerSourceDefaultsToDocker(t *testing.T) {
	if got := loadWith(t, "").Docker.Source; got != "docker" {
		t.Errorf("default source = %q, want docker", got)
	}
}

func TestDockerSourceCanBePodmanFromEnv(t *testing.T) {
	t.Setenv("VITALSVG_DOCKER_SOURCE", "podman")
	if got := loadWith(t, "").Docker.Source; got != "podman" {
		t.Errorf("source = %q, want podman", got)
	}
}

func TestDockerSourceCanBePodmanFromYAML(t *testing.T) {
	if got := loadWith(t, "docker:\n  source: podman\n").Docker.Source; got != "podman" {
		t.Errorf("source = %q, want podman", got)
	}
}

func TestDockerSourceRejectsAnythingButDockerOrPodman(t *testing.T) {
	t.Setenv("VITALSVG_DOCKER_SOURCE", "../etc")
	if got := loadWith(t, "").Docker.Source; got != "docker" {
		t.Errorf("hostile source = %q, must fall back to docker", got)
	}
}
