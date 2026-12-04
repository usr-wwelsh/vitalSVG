package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wwelsh/vitalsvg/store"
)

func get(t *testing.T, path string) int {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	rec := httptest.NewRecorder()
	New(st).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code
}

func TestBadgeSourcesAreAnAllowlistOfDockerPodmanProxmox(t *testing.T) {
	for _, src := range []string{"docker", "podman", "proxmox"} {
		if code := get(t, "/badge/"+src+"/x/status.svg"); code != http.StatusOK {
			t.Errorf("source %s: status %d, want 200", src, code)
		}
	}
	if code := get(t, "/badge/lxc/x/status.svg"); code != http.StatusBadRequest {
		t.Errorf("unknown source: status %d, want 400", code)
	}
}
