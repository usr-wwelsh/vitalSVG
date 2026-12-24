package server

import (
	"time"

	"github.com/wwelsh/vitalsvg/store"
)

const trendPoints = 60

type vitals struct {
	status                                  int
	cpu, ram, ramUsed, ramLimit, uptimeSecs float64
}

type resourceView struct {
	Source   string
	Name     string
	Status   string
	CPU      float64
	RAM      float64
	Uptime   float64
	CPUTrend []float64
	RAMTrend []float64
}

func (s *Server) latest(res store.Resource, metric string) float64 {
	if m, _ := s.store.QueryLatest(res.Source, res.Name, metric); m != nil {
		return m.Value
	}
	return 0
}

func (s *Server) vitals(res store.Resource) vitals {
	v := vitals{
		status:     int(s.latest(res, "status")),
		cpu:        s.latest(res, "cpu"),
		ram:        s.latest(res, "ram"),
		ramUsed:    s.latest(res, "ram_used"),
		ramLimit:   s.latest(res, "ram_limit"),
		uptimeSecs: s.latest(res, "uptime"),
	}
	if v.status == 0 {
		if lastOn, _ := s.store.QueryLastOnline(res.Source, res.Name); lastOn > 0 {
			v.uptimeSecs = float64(time.Now().Unix() - lastOn)
		}
	}
	return v
}

func statusName(status int) string {
	switch status {
	case 0:
		return "offline"
	case 1:
		return "online"
	case 2:
		return "degraded"
	}
	return "unknown"
}

func downsample(series []store.Metric) []float64 {
	n := min(len(series), trendPoints)
	out := make([]float64, n)
	for i := range out {
		bucket := series[i*len(series)/n : (i+1)*len(series)/n]
		for _, m := range bucket {
			out[i] += m.Value
		}
		out[i] /= float64(len(bucket))
	}
	return out
}
