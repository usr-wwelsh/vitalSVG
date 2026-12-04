package badge

import (
	"bytes"
	"strings"
	"testing"
)

func row(source, name string) MasterRow {
	r := NewMasterRow(name, 1, 3600, 1, 1, 1<<20, 1<<30, nil, nil)
	r.Source = source
	return r
}

func render(t *testing.T, grouped bool, rows ...MasterRow) string {
	t.Helper()
	var b bytes.Buffer
	if err := RenderMaster(&b, "VitalSVG", "", ParseTheme(nil), rows, grouped); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestGroupsAppearAsLabelledHeadersWithCounts(t *testing.T) {
	svg := render(t, true, row("proxmox", "adguard"), row("podman", "nginx"), row("podman", "navidrome"))
	for _, want := range []string{"PODMAN", "LXC", "· 2", "· 1"} {
		if !strings.Contains(svg, want) {
			t.Errorf("missing %q in grouped master badge", want)
		}
	}
}

func TestPodmanGroupComesBeforeLXCAndRowsAreAlphabetical(t *testing.T) {
	svg := render(t, true, row("proxmox", "adguard"), row("podman", "nginx"), row("podman", "navidrome"))
	order := []string{"PODMAN", ">navidrome<", ">nginx<", "LXC", ">adguard<"}
	last := -1
	for _, s := range order {
		i := strings.Index(svg, s)
		if i < 0 || i < last {
			t.Fatalf("%q out of order or missing", s)
		}
		last = i
	}
}

func TestEachGroupHasItsOwnAccent(t *testing.T) {
	svg := render(t, true, row("proxmox", "adguard"), row("podman", "nginx"))
	if !strings.Contains(svg, groupAccent["podman"]) || !strings.Contains(svg, groupAccent["proxmox"]) {
		t.Error("podman and lxc groups must carry their accent colors")
	}
	if groupAccent["podman"] == groupAccent["proxmox"] {
		t.Error("group accents must differ")
	}
}

func TestUngroupedBadgeHasNoHeaders(t *testing.T) {
	svg := render(t, false, row("proxmox", "adguard"), row("podman", "nginx"))
	if strings.Contains(svg, "PODMAN") || strings.Contains(svg, "LXC") {
		t.Error("ungrouped badge must stay flat")
	}
}

func TestHeightCoversHeadersAndRows(t *testing.T) {
	flat := render(t, false, row("proxmox", "a"), row("podman", "b"))
	grouped := render(t, true, row("proxmox", "a"), row("podman", "b"))
	h := func(s string) string { i := strings.Index(s, `height="`); return s[i : i+14] }
	if h(flat) == h(grouped) {
		t.Error("grouped badge must be taller by the header rows")
	}
}

func TestUnknownSourceGetsUppercasedLabelAfterKnownGroups(t *testing.T) {
	svg := render(t, true, row("zeta", "z1"), row("podman", "p1"))
	if strings.Index(svg, "ZETA") < strings.Index(svg, "PODMAN") {
		t.Error("unknown sources sort after known groups")
	}
}
