package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/wwelsh/vitalsvg/badge"
	"github.com/wwelsh/vitalsvg/store"
)

func TestOfflineSparklineIsRed(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now().Unix()
	if err := st.InsertBatch([]store.Metric{
		{Source: "docker", Name: "x", Metric: "cpu", Value: 5, Ts: now - 60},
		{Source: "docker", Name: "x", Metric: "cpu", Value: 0, Ts: now},
		{Source: "docker", Name: "x", Metric: "status", Value: 0, Ts: now},
	}); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	New(st).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/badge/docker/x/sparkline.svg?metric=cpu", nil))

	if svg := rec.Body.String(); !strings.Contains(svg, badge.ColorRed) || strings.Contains(svg, badge.ColorGreen) {
		t.Error("offline sparkline must be red, not green")
	}
}
