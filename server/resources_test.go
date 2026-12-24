package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wwelsh/vitalsvg/store"
)

func listResources(t *testing.T, metrics []store.Metric) []resourceView {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.InsertBatch(metrics); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	New(st).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/resources", nil))
	var out []resourceView
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func metric(name string, value float64, ts int64) store.Metric {
	return store.Metric{Source: "docker", Name: "x", Metric: name, Value: value, Ts: ts}
}

func TestResourceListReportsLatestVitals(t *testing.T) {
	now := time.Now().Unix()
	got := listResources(t, []store.Metric{
		metric("status", 1, now),
		metric("cpu", 9, now-60),
		metric("cpu", 5, now),
		metric("ram", 40, now),
		metric("uptime", 3600, now),
	})[0]

	if got.Status != "online" || got.CPU != 5 || got.RAM != 40 || got.Uptime != 3600 {
		t.Errorf("got %+v", got)
	}
}

func TestResourceListReportsDowntimeForOfflineResources(t *testing.T) {
	now := time.Now().Unix()
	got := listResources(t, []store.Metric{
		metric("status", 1, now-600),
		metric("status", 0, now),
		metric("uptime", 0, now),
	})[0]

	if got.Status != "offline" || got.Uptime < 600 || got.Uptime > 660 {
		t.Errorf("got %+v", got)
	}
}

func TestResourceListDownsamplesTrends(t *testing.T) {
	now := time.Now().Unix()
	var metrics []store.Metric
	for i := range 600 {
		metrics = append(metrics, metric("cpu", float64(i), now-600+int64(i)))
	}
	got := listResources(t, metrics)[0].CPUTrend

	if len(got) != trendPoints || got[0] != 4.5 || got[len(got)-1] != 594.5 {
		t.Errorf("got %d points: %v", len(got), got)
	}
}
