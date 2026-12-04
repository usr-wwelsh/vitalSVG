package collector

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const resourcesJSON = `{"data":[
{"type":"qemu","name":"sites","vmid":202,"status":"running","cpu":0.1,"maxcpu":2,"mem":6000000000,"maxmem":6200000000,"uptime":100},
{"type":"qemu","name":"parked","vmid":203,"status":"stopped","maxmem":1000000000},
{"type":"lxc","name":"adguard","vmid":104,"status":"running","cpu":0.1,"maxcpu":1,"mem":100000000,"maxmem":512000000,"uptime":100}
]}`

func collectFake(t *testing.T) map[string]bool {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(resourcesJSON))
	}))
	defer srv.Close()
	metrics, err := NewProxmox(strings.TrimPrefix(srv.URL, "https://"), "u@pam!t", "s", true).Collect()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range metrics {
		got[m.Name+"/"+m.Kind] = true
	}
	return got
}

func TestVMsAreIgnoredBecausePodmanContainersAreTheRealWorkload(t *testing.T) {
	for k := range collectFake(t) {
		if strings.HasPrefix(k, "sites/") || strings.HasPrefix(k, "parked/") {
			t.Errorf("qemu guests must not report anything, got %s", k)
		}
	}
}

func TestContainersAreStillReported(t *testing.T) {
	got := collectFake(t)
	for _, k := range []string{"status", "cpu", "ram", "ram_used", "ram_limit", "uptime"} {
		if !got["adguard/"+k] {
			t.Errorf("lxc must report %s", k)
		}
	}
}
