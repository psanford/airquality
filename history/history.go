// Package history keeps an in-memory time series of sensor readings,
// averaged into fixed width buckets.
package history

import (
	"sync"
	"time"

	"github.com/psanford/airquality/pms5003"
)

type Point struct {
	Time time.Time `json:"t"`

	PM1_0 float64 `json:"pm1_0"`
	PM2_5 float64 `json:"pm2_5"`
	PM10  float64 `json:"pm10"`

	Count0_3um float64 `json:"c0_3"`
	Count0_5um float64 `json:"c0_5"`
	Count1_0um float64 `json:"c1_0"`
	Count2_5um float64 `json:"c2_5"`
	Count5_0um float64 `json:"c5_0"`
	Count10um  float64 `json:"c10"`
}

type History struct {
	mu         sync.Mutex
	resolution time.Duration
	maxPoints  int
	points     []Point

	cur      Point
	curCount int
	latest   *pms5003.Reading
}

func New(resolution, retention time.Duration) *History {
	return &History{
		resolution: resolution,
		maxPoints:  int(retention / resolution),
	}
}

func (h *History) Add(r *pms5003.Reading) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.latest = r

	bucket := r.Time.Truncate(h.resolution)
	if h.curCount > 0 && !bucket.Equal(h.cur.Time) {
		h.flush()
	}

	if h.curCount == 0 {
		h.cur = Point{Time: bucket}
	}
	h.curCount++

	n := float64(h.curCount)
	avg := func(prev *float64, v uint16) {
		*prev += (float64(v) - *prev) / n
	}
	avg(&h.cur.PM1_0, r.PM1_0Atm)
	avg(&h.cur.PM2_5, r.PM2_5Atm)
	avg(&h.cur.PM10, r.PM10Atm)
	avg(&h.cur.Count0_3um, r.Count0_3um)
	avg(&h.cur.Count0_5um, r.Count0_5um)
	avg(&h.cur.Count1_0um, r.Count1_0um)
	avg(&h.cur.Count2_5um, r.Count2_5um)
	avg(&h.cur.Count5_0um, r.Count5_0um)
	avg(&h.cur.Count10um, r.Count10um)
}

func (h *History) flush() {
	h.points = append(h.points, h.cur)
	if over := len(h.points) - h.maxPoints; over > 0 {
		h.points = append(h.points[:0], h.points[over:]...)
	}
	h.curCount = 0
}

// Points returns all completed buckets newer than since, followed by
// the in-progress bucket.
func (h *History) Points(since time.Time) []Point {
	h.mu.Lock()
	defer h.mu.Unlock()

	out := make([]Point, 0, len(h.points)+1)
	for _, p := range h.points {
		if !p.Time.Before(since) {
			out = append(out, p)
		}
	}
	if h.curCount > 0 {
		out = append(out, h.cur)
	}
	return out
}

func (h *History) Latest() *pms5003.Reading {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.latest
}
