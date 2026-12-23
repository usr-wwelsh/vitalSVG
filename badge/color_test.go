package badge

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func svg(t *testing.T, f func(io.Writer) error) string {
	t.Helper()
	var b bytes.Buffer
	if err := f(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestHealthyBadgesAreGreen(t *testing.T) {
	for name, f := range map[string]func(io.Writer) error{
		"status": func(w io.Writer) error { return RenderStatus(w, "a", "online") },
		"cpu":    func(w io.Writer) error { return RenderMetric(w, "a cpu", 5, "%") },
		"uptime": func(w io.Writer) error { return RenderMetric(w, "a", 3600, "uptime") },
	} {
		if s := svg(t, f); !strings.Contains(s, ColorGreen) {
			t.Errorf("%s badge must be green when healthy", name)
		}
	}
}

func TestMasterTextIsAtLeastTenPixels(t *testing.T) {
	s := render(t, true, row("podman", "a"))
	for _, small := range []string{`font-size="8`, `font-size="9`} {
		if strings.Contains(s, small) {
			t.Errorf("found %s", small)
		}
	}
}

func TestMasterNumbersAreRightAligned(t *testing.T) {
	r := NewMasterRow("a", 1, 3600, 1, 1, 1, 100, nil, nil)
	s := render(t, false, r)
	for _, v := range []string{r.Uptime, r.CPUPct, r.RAMPct} {
		i := strings.Index(s, ">"+v+"<")
		if i < 0 || !strings.Contains(s[strings.LastIndex(s[:i], "<text"):i], `text-anchor="end"`) {
			t.Errorf("%q must be right-aligned", v)
		}
	}
}

func TestSparklineMatchesBadgeHeightAndLabelBlock(t *testing.T) {
	s := svg(t, func(w io.Writer) error { return RenderSparkline(w, "a cpu", []DataPoint{{1, 1}, {2, 2}}) })
	if !strings.Contains(s, `height="20"`) || !strings.Contains(s, `fill="#555"`) || !strings.Contains(s, ColorGreen) {
		t.Error("sparkline must be a 20px green badge with a label block")
	}
}
