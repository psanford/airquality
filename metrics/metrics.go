package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/psanford/airquality/pms5003"
)

type Metrics struct {
	pm          *prometheus.GaugeVec
	particles   *prometheus.GaugeVec
	lastReading prometheus.Gauge
	readings    prometheus.Counter
	readErrors  *prometheus.CounterVec
}

func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		pm: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "airquality_pm_ug_per_m3",
			Help: "Particulate matter mass concentration in micrograms per cubic meter.",
		}, []string{"size", "calibration"}),
		particles: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "airquality_particles_per_deciliter",
			Help: "Number of particles with diameter beyond size in 0.1L of air.",
		}, []string{"size"}),
		lastReading: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "airquality_last_reading_timestamp_seconds",
			Help: "Unix time of the most recent successful sensor reading.",
		}),
		readings: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "airquality_sensor_readings_total",
			Help: "Number of successful sensor readings.",
		}),
		readErrors: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "airquality_sensor_errors_total",
			Help: "Number of sensor read errors.",
		}, []string{"type"}),
	}

	reg.MustRegister(m.pm, m.particles, m.lastReading, m.readings, m.readErrors)

	return m
}

func (m *Metrics) Observe(r *pms5003.Reading) {
	m.pm.WithLabelValues("pm1.0", "cf1").Set(float64(r.PM1_0CF1))
	m.pm.WithLabelValues("pm2.5", "cf1").Set(float64(r.PM2_5CF1))
	m.pm.WithLabelValues("pm10", "cf1").Set(float64(r.PM10CF1))
	m.pm.WithLabelValues("pm1.0", "atmospheric").Set(float64(r.PM1_0Atm))
	m.pm.WithLabelValues("pm2.5", "atmospheric").Set(float64(r.PM2_5Atm))
	m.pm.WithLabelValues("pm10", "atmospheric").Set(float64(r.PM10Atm))

	m.particles.WithLabelValues("0.3um").Set(float64(r.Count0_3um))
	m.particles.WithLabelValues("0.5um").Set(float64(r.Count0_5um))
	m.particles.WithLabelValues("1.0um").Set(float64(r.Count1_0um))
	m.particles.WithLabelValues("2.5um").Set(float64(r.Count2_5um))
	m.particles.WithLabelValues("5.0um").Set(float64(r.Count5_0um))
	m.particles.WithLabelValues("10um").Set(float64(r.Count10um))

	m.lastReading.Set(float64(r.Time.UnixNano()) / 1e9)
	m.readings.Inc()
}

func (m *Metrics) Error(typ string) {
	m.readErrors.WithLabelValues(typ).Inc()
}
