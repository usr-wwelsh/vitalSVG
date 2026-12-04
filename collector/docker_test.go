package collector

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func fakeEngine(t *testing.T) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "engine.sock")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/containers/json") {
			w.Write([]byte(`[{"Id":"abc","Names":["/navidrome"],"State":"exited","Status":"Exited","Created":1}]`))
		}
	}))
	srv.Listener = l
	srv.Start()
	t.Cleanup(srv.Close)
	return sock
}

func TestEngineMetricsCarryTheConfiguredSource(t *testing.T) {
	metrics, err := NewDocker(fakeEngine(t), "podman").Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(metrics) == 0 {
		t.Fatal("expected metrics")
	}
	for _, m := range metrics {
		if m.Source != "podman" {
			t.Fatalf("source = %q, want podman", m.Source)
		}
	}
}

func TestCollectorNameFollowsTheSource(t *testing.T) {
	if got := NewDocker("/x", "podman").Name(); got != "podman" {
		t.Errorf("name = %q, want podman", got)
	}
}
