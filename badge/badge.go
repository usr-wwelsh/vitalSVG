package badge

import (
	"embed"
	"fmt"
	"io"
	"math"
	"net/url"
	"sort"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var templates *template.Template

func init() {
	funcMap := template.FuncMap{
		"add":  func(a, b int) int { return a + b },
		"mul":  func(a, b int) int { return a * b },
		"even": func(i int) bool { return i%2 == 0 },
		"last": func(i, length int) bool { return i >= length-1 },
	}
	templates = template.Must(template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.tmpl"))
}

// StatusData holds the template data for a status/metric badge.
type StatusData struct {
	Label      string
	Value      string
	Color      string
	LabelWidth int
	ValueWidth int
	TotalWidth int
	LabelX     int // center of label section, scaled 10x for SVG
	ValueX     int // center of value section, scaled 10x for SVG
}

// SparklineData holds the template data for a sparkline badge.
type SparklineData struct {
	Label      string
	Color      string
	Width      int
	Height     int
	Points     string // SVG polyline points for the line
	AreaPoints string // SVG polyline points for the filled area
	MidX       int
	LabelWidth int
	LabelX     int
}

// DataPoint is a single value in a time series.
type DataPoint struct {
	Value float64
	Time  int64 // unix timestamp
}

// Color constants matching shields.io palette.
const (
	ColorGreen  = "#4c1"
	ColorYellow = "#dfb317"
	ColorRed    = "#e05d44"
	ColorGray   = "#9f9f9f"
)

// estimateTextWidth approximates the pixel width of text rendered in Verdana 11px.
func estimateTextWidth(s string) int {
	w := 0.0
	for _, c := range s {
		switch {
		case c >= 'A' && c <= 'Z':
			w += 7.5
		case c >= '0' && c <= '9':
			w += 6.5
		case c == ' ':
			w += 3.0
		case c == '.' || c == ':':
			w += 3.5
		case c == '%':
			w += 8.0
		default:
			w += 6.1
		}
	}
	return int(math.Ceil(w))
}

func newStatusData(label, value, color string) StatusData {
	lw := estimateTextWidth(label) + 10 // padding
	vw := estimateTextWidth(value) + 10
	return StatusData{
		Label:      label,
		Value:      value,
		Color:      color,
		LabelWidth: lw,
		ValueWidth: vw,
		TotalWidth: lw + vw,
		LabelX:     lw * 5,       // center of label, scaled 10x
		ValueX:     lw*10 + vw*5, // center of value section, scaled 10x
	}
}

// StatusColor returns a color based on the status string.
func StatusColor(status string) string {
	switch strings.ToLower(status) {
	case "online", "running", "healthy":
		return ColorGreen
	case "degraded", "unhealthy", "paused":
		return ColorYellow
	case "offline", "stopped", "exited", "dead":
		return ColorRed
	default:
		return ColorGray
	}
}

// MetricColor returns a color based on a percentage value (0-100).
func MetricColor(pct float64) string {
	switch {
	case pct >= 85:
		return ColorRed
	case pct >= 60:
		return ColorYellow
	default:
		return ColorGreen
	}
}

// RenderStatus writes a status badge SVG to w.
func RenderStatus(w io.Writer, label, status string) error {
	data := newStatusData(label, status, StatusColor(status))
	return templates.ExecuteTemplate(w, "status.svg.tmpl", data)
}

// RenderMetric writes a metric badge SVG to w.
func RenderMetric(w io.Writer, label string, value float64, unit string) error {
	return renderMetricWithColor(w, label, value, unit, "")
}

// RenderMetricOffline writes a metric badge SVG with red color to indicate offline.
func RenderMetricOffline(w io.Writer, label string, value float64, unit string) error {
	return renderMetricWithColor(w, label, value, unit, ColorRed)
}

func renderMetricWithColor(w io.Writer, label string, value float64, unit string, forceColor string) error {
	var display string
	var color string

	switch unit {
	case "%":
		display = fmt.Sprintf("%.1f%%", value)
		color = MetricColor(value)
	case "uptime":
		display = formatUptime(value)
		color = ColorGreen
	default:
		display = fmt.Sprintf("%.1f %s", value, unit)
		color = ColorGreen
	}

	if forceColor != "" {
		color = forceColor
	}

	data := newStatusData(label, display, color)
	return templates.ExecuteTemplate(w, "metric.svg.tmpl", data)
}

// RenderSparkline writes a sparkline badge SVG to w.
func RenderSparkline(w io.Writer, label string, points []DataPoint) error {
	return renderSparkline(w, label, points, "")
}

// RenderSparklineOffline writes a red sparkline badge to indicate offline.
func RenderSparklineOffline(w io.Writer, label string, points []DataPoint) error {
	return renderSparkline(w, label, points, ColorRed)
}

func renderSparkline(w io.Writer, label string, points []DataPoint, forceColor string) error {
	const chartW = 80
	labelW := estimateTextWidth(label) + 10
	chartTop, chartBottom := 3.0, 17.0

	data := SparklineData{
		Label:      label,
		Color:      ColorGreen,
		Width:      labelW + chartW,
		Height:     20,
		MidX:       labelW + chartW/2,
		LabelWidth: labelW,
		LabelX:     labelW * 5,
	}

	if len(points) >= 2 {
		// Find min/max for normalization
		minVal, maxVal := points[0].Value, points[0].Value
		for _, p := range points[1:] {
			if p.Value < minVal {
				minVal = p.Value
			}
			if p.Value > maxVal {
				maxVal = p.Value
			}
		}

		// Determine color from latest value
		latest := points[len(points)-1].Value
		if maxVal <= 100 { // assume percentage
			data.Color = MetricColor(latest)
		}

		valRange := maxVal - minVal
		if valRange == 0 {
			valRange = 1 // avoid division by zero, draws flat line at midpoint
		}

		chartLeft := float64(labelW) + 4
		chartRight := float64(data.Width) - 4
		chartWidth := chartRight - chartLeft
		chartHeight := chartBottom - chartTop

		var linePts, areaPts []string
		for i, p := range points {
			x := chartLeft + (float64(i)/float64(len(points)-1))*chartWidth
			y := chartBottom - ((p.Value-minVal)/valRange)*chartHeight
			pt := fmt.Sprintf("%.1f,%.1f", x, y)
			linePts = append(linePts, pt)
			areaPts = append(areaPts, pt)
		}

		// Close the area polygon along the bottom
		areaPts = append(areaPts, fmt.Sprintf("%.1f,%.1f", chartRight, chartBottom))
		areaPts = append(areaPts, fmt.Sprintf("%.1f,%.1f", chartLeft, chartBottom))

		data.Points = strings.Join(linePts, " ")
		data.AreaPoints = strings.Join(areaPts, " ")
	}

	if forceColor != "" {
		data.Color = forceColor
	}

	return templates.ExecuteTemplate(w, "sparkline.svg.tmpl", data)
}

// MasterRow holds data for one container row in the master badge.
type MasterRow struct {
	Name        string
	Status      string
	StatusColor string
	Uptime      string
	CPUPct      string
	CPUColor    string
	CPUPoints   string
	CPUArea     string
	RAMPct      string
	RAMColor    string
	RAMPoints   string
	RAMArea     string

	Source    string
	CPUSeries []DataPoint
	RAMSeries []DataPoint

	Header bool
	Label  string
	Count  int
	Accent string
	Y      int
	H      int
	Alt    bool
	Last   bool
}

// Theme holds the chrome colors for the master badge.
type Theme struct {
	Bg     string // page background
	Header string // header/title bar
	RowAlt string // alternating row + column-header band
	Border string // separators
	Text   string // primary text
	Muted  string // secondary text
}

// Each theme carries a signature accent in Muted (column headers, source,
// uptime) so the presets read as distinct rather than near-identical greys.
var themes = map[string]Theme{
	"dark":      {Bg: "#1b1f24", Header: "#272c33", RowAlt: "#222830", Border: "#383e47", Text: "#e6edf3", Muted: "#8b949e"},
	"light":     {Bg: "#ffffff", Header: "#f0f3f6", RowAlt: "#f6f8fa", Border: "#d0d7de", Text: "#1f2328", Muted: "#57606a"},
	"dracula":   {Bg: "#282a36", Header: "#383a4c", RowAlt: "#2f3142", Border: "#44475a", Text: "#f8f8f2", Muted: "#bd93f9"},
	"nord":      {Bg: "#2e3440", Header: "#3b4252", RowAlt: "#353c4a", Border: "#434c5e", Text: "#eceff4", Muted: "#88c0d0"},
	"solarized": {Bg: "#002b36", Header: "#073642", RowAlt: "#063540", Border: "#0a4654", Text: "#93a1a1", Muted: "#2aa198"},
	"rosepine":  {Bg: "#191724", Header: "#26233a", RowAlt: "#211f30", Border: "#403d52", Text: "#e0def4", Muted: "#c4a7e7"},
}

// ParseTheme builds a Theme from URL query params: ?theme=<preset> selects a
// preset, and individual params (bg, header, rowalt, border, text, muted)
// override single colors with hex values (with or without a leading #).
func ParseTheme(q url.Values) Theme {
	t := themes["dark"]
	if preset, ok := themes[q.Get("theme")]; ok {
		t = preset
	}
	for param, field := range map[string]*string{
		"bg": &t.Bg, "header": &t.Header, "rowalt": &t.RowAlt,
		"border": &t.Border, "text": &t.Text, "muted": &t.Muted,
	} {
		if c := hexColor(q.Get(param)); c != "" {
			*field = c
		}
	}
	return t
}

// hexColor validates a 3- or 6-digit hex color and returns it with a leading #,
// or "" if invalid. The leading # is optional in the input (it's a URL fragment).
func hexColor(s string) string {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 3 && len(s) != 6 {
		return ""
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return ""
		}
	}
	return "#" + s
}

// truncateName shortens a name with an ellipsis if it exceeds maxWidth (in the
// estimateTextWidth scale used for 11px text).
func truncateName(name string, maxWidth float64) string {
	if float64(estimateTextWidth(name)) <= maxWidth {
		return name
	}
	runes := []rune(name)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		if float64(estimateTextWidth(string(runes)+"…")) <= maxWidth {
			break
		}
	}
	return string(runes) + "…"
}

// MasterData holds the template data for the master overview badge.
type MasterData struct {
	Title  string
	Source string
	Width  int
	Height int
	Theme  Theme
	Rows   []MasterRow
}

const (
	masterWidth   = 540
	masterRowH    = 28
	masterHeaderH = 48 // 28px title + 20px column headers
	masterPadBot  = 6
	masterChartW  = 70.0
	masterChartH  = 14.0
	masterCPUX    = 302.0
	masterRAMX    = 462.0
)

// buildMiniSparkline generates SVG polyline points for a mini inline sparkline.
func buildMiniSparkline(points []DataPoint, x0, y0, w, h float64) (line, area string) {
	if len(points) < 2 {
		return "", ""
	}

	minVal, maxVal := points[0].Value, points[0].Value
	for _, p := range points[1:] {
		if p.Value < minVal {
			minVal = p.Value
		}
		if p.Value > maxVal {
			maxVal = p.Value
		}
	}

	valRange := maxVal - minVal
	if valRange == 0 {
		valRange = 1
	}

	var linePts, areaPts []string
	for i, p := range points {
		px := x0 + (float64(i)/float64(len(points)-1))*w
		py := y0 + h - ((p.Value-minVal)/valRange)*h
		pt := fmt.Sprintf("%.1f,%.1f", px, py)
		linePts = append(linePts, pt)
		areaPts = append(areaPts, pt)
	}

	areaPts = append(areaPts, fmt.Sprintf("%.1f,%.1f", x0+w, y0+h))
	areaPts = append(areaPts, fmt.Sprintf("%.1f,%.1f", x0, y0+h))

	return strings.Join(linePts, " "), strings.Join(areaPts, " ")
}

// NewMasterRow creates a MasterRow from raw metric data.
func NewMasterRow(name string, status int, uptime, cpuPct, ramPct, ramUsed, ramLimit float64, cpuSeries, ramSeries []DataPoint) MasterRow {
	// Budget is conservative: names render bold and often fall back to DejaVu
	// Sans (wider than Verdana), so estimateTextWidth undershoots actual width.
	row := MasterRow{Name: truncateName(name, 90), CPUSeries: cpuSeries, RAMSeries: ramSeries}

	// Status
	switch status {
	case 0:
		row.Status = "offline"
		row.StatusColor = ColorRed
	case 1:
		row.Status = "online"
		row.StatusColor = ColorGreen
	case 2:
		row.Status = "degraded"
		row.StatusColor = ColorYellow
	default:
		row.Status = "unknown"
		row.StatusColor = ColorGray
	}

	// Uptime / Downtime
	if status == 0 && uptime > 0 {
		row.Uptime = formatUptime(uptime) + " down"
	} else {
		row.Uptime = formatUptime(uptime)
	}

	// CPU
	row.CPUPct = fmt.Sprintf("%.1f%%", cpuPct)
	row.CPUColor = MetricColor(cpuPct)

	// RAM
	if ramLimit > 0 {
		row.RAMPct = fmt.Sprintf("%s/%s", formatBytes(ramUsed), formatBytes(ramLimit))
	} else {
		row.RAMPct = fmt.Sprintf("%.1f%%", ramPct)
	}
	row.RAMColor = MetricColor(ramPct)

	// Force red on all metrics when offline
	if status == 0 {
		row.CPUColor = ColorRed
		row.RAMColor = ColorRed
	}

	return row
}

const masterGroupH = 20

var groupAccent = map[string]string{
	"podman":  "#58a6ff",
	"docker":  "#58a6ff",
	"proxmox": "#a371f7",
}

var groupLabel = map[string]string{
	"podman":  "PODMAN",
	"docker":  "DOCKER",
	"proxmox": "LXC",
}

var groupOrder = []string{"podman", "docker", "proxmox"}

const fallbackAccent = "#8b949e"

func groupRank(source string) int {
	for i, s := range groupOrder {
		if s == source {
			return i
		}
	}
	return len(groupOrder)
}

func labelFor(source string) string {
	if l, ok := groupLabel[source]; ok {
		return l
	}
	return strings.ToUpper(source)
}

func accentFor(source string) string {
	if a, ok := groupAccent[source]; ok {
		return a
	}
	return fallbackAccent
}

func groupRows(rows []MasterRow) []MasterRow {
	sorted := append([]MasterRow(nil), rows...)
	sort.SliceStable(sorted, func(i, j int) bool {
		ri, rj := groupRank(sorted[i].Source), groupRank(sorted[j].Source)
		if ri != rj {
			return ri < rj
		}
		if sorted[i].Source != sorted[j].Source {
			return sorted[i].Source < sorted[j].Source
		}
		return sorted[i].Name < sorted[j].Name
	})

	var out []MasterRow
	for i := 0; i < len(sorted); {
		j := i
		for j < len(sorted) && sorted[j].Source == sorted[i].Source {
			j++
		}
		src := sorted[i].Source
		out = append(out, MasterRow{Header: true, Label: labelFor(src), Count: j - i, Accent: accentFor(src), Source: src})
		for _, r := range sorted[i:j] {
			r.Accent = accentFor(src)
			out = append(out, r)
		}
		i = j
	}
	return out
}

func layoutRows(rows []MasterRow) (int, []MasterRow) {
	y := masterHeaderH
	alt := 0
	lastOfGroup := func(i int) bool { return i == len(rows)-1 || rows[i+1].Header }
	for i := range rows {
		r := &rows[i]
		r.Y = y
		if r.Header {
			r.H = masterGroupH
			alt = 0
		} else {
			r.H = masterRowH
			r.Alt = alt%2 == 1
			alt++
			r.Last = lastOfGroup(i)
			chartY := float64(y) + 7
			r.CPUPoints, r.CPUArea = buildMiniSparkline(r.CPUSeries, masterCPUX, chartY, masterChartW, masterChartH)
			r.RAMPoints, r.RAMArea = buildMiniSparkline(r.RAMSeries, masterRAMX, chartY, masterChartW, masterChartH)
		}
		y += r.H
	}
	return y + masterPadBot, rows
}

// RenderMaster writes the master overview badge SVG to w.
func RenderMaster(w io.Writer, title, source string, theme Theme, rows []MasterRow, grouped bool) error {
	if grouped {
		rows = groupRows(rows)
	} else {
		rows = append([]MasterRow(nil), rows...)
	}
	height, rows := layoutRows(rows)

	data := MasterData{
		Title:  title,
		Source: source,
		Width:  masterWidth,
		Height: height,
		Theme:  theme,
		Rows:   rows,
	}

	return templates.ExecuteTemplate(w, "master.svg.tmpl", data)
}

// RenderUnknown writes a gray "unknown" badge SVG to w.
func RenderUnknown(w io.Writer, label string) error {
	data := newStatusData(label, "unknown", ColorGray)
	return templates.ExecuteTemplate(w, "status.svg.tmpl", data)
}

// RenderRAM writes a RAM badge showing used/total GB.
func RenderRAM(w io.Writer, label string, pct, used, limit float64) error {
	display := fmt.Sprintf("%s/%s", formatBytes(used), formatBytes(limit))
	color := MetricColor(pct)
	data := newStatusData(label, display, color)
	return templates.ExecuteTemplate(w, "metric.svg.tmpl", data)
}

// RenderRAMOffline writes a RAM badge with red color to indicate offline.
func RenderRAMOffline(w io.Writer, label string, pct, used, limit float64) error {
	display := fmt.Sprintf("%s/%s", formatBytes(used), formatBytes(limit))
	data := newStatusData(label, display, ColorRed)
	return templates.ExecuteTemplate(w, "metric.svg.tmpl", data)
}

func formatBytes(b float64) string {
	switch {
	case b >= 1<<30:
		return fmt.Sprintf("%.1fG", b/(1<<30))
	case b >= 1<<20:
		return fmt.Sprintf("%.0fM", b/(1<<20))
	case b >= 1<<10:
		return fmt.Sprintf("%.0fK", b/(1<<10))
	default:
		return fmt.Sprintf("%.0fB", b)
	}
}

func formatUptime(seconds float64) string {
	s := int(seconds)
	days := s / 86400
	hours := (s % 86400) / 3600
	mins := (s % 3600) / 60

	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	default:
		return fmt.Sprintf("%dm", mins)
	}
}
