package main

import (
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/psanford/airquality/history"
	"github.com/psanford/airquality/metrics"
	"github.com/psanford/airquality/pms5003"
	"github.com/psanford/airquality/webserver"
)

var (
	device     = flag.String("device", "/dev/ttyS0", "Serial device the PMS5003 is connected to")
	listenAddr = flag.String("listen", ":8080", "HTTP listen address")
	retention  = flag.Duration("retention", 24*time.Hour, "How much history to keep in memory")
	resolution = flag.Duration("resolution", time.Minute, "History bucket size")
)

func main() {
	flag.Parse()

	lgr := slog.New(slog.NewTextHandler(os.Stdout, nil))

	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	m := metrics.New(reg)
	hist := history.New(*resolution, *retention)

	go readLoop(lgr, hist, m)

	lgr.Info("starting_webserver", "addr", *listenAddr)
	err := http.ListenAndServe(*listenAddr, webserver.New(hist, reg))
	lgr.Error("listen_and_serve_err", "err", err)
	os.Exit(1)
}

func readLoop(lgr *slog.Logger, hist *history.History, m *metrics.Metrics) {
	for {
		err := readSensor(lgr, hist, m)
		lgr.Error("sensor_err", "device", *device, "err", err)
		time.Sleep(5 * time.Second)
	}
}

func readSensor(lgr *slog.Logger, hist *history.History, m *metrics.Metrics) error {
	sensor, err := pms5003.Open(*device)
	if err != nil {
		m.Error("open")
		return err
	}
	defer sensor.Close()

	lgr.Info("sensor_opened", "device", *device)

	for {
		r, err := sensor.Read()
		if errors.Is(err, pms5003.ErrChecksum) {
			m.Error("checksum")
			continue
		} else if err != nil {
			m.Error("read")
			return err
		}

		m.Observe(r)
		hist.Add(r)
	}
}
