# airquality

A small PMS5003 particulate matter monitor for a Raspberry Pi, intended to be
deployed with [gokrazy](https://gokrazy.org).

It reads the sensor over the Pi's GPIO UART, keeps a rolling in-memory history
and serves:

- `/` a web page with current readings, US AQI and graphs
- `/metrics` Prometheus metrics
- `/api/current` and `/api/history?window=6h` JSON

## Wiring (Pi Zero W)

| PMS5003 pin   | Pi header pin          |
|---------------|------------------------|
| 1 VCC         | 2 or 4 (5V)            |
| 2 GND         | 6 (GND)                |
| 3 SET         | not connected          |
| 4 RX          | 8 (GPIO14 / TXD)       |
| 5 TX          | 10 (GPIO15 / RXD)      |
| 6 RESET       | not connected          |
| 7, 8          | not connected          |

The sensor needs 5V power for its fan, but its data pins are 3.3V logic so they
can be connected directly to the Pi. SET and RESET are pulled up inside the
sensor.

## gokrazy config

The serial port on GPIO14/15 is used for gokrazy's serial console by default.
Set `SerialConsole` to `disabled` so the kernel doesn't write to it while
keeping the UART enabled (`off` would disable the UART entirely):

```json
{
    "SerialConsole": "disabled",
    "Packages": [
        "github.com/psanford/airquality"
    ],
    "PackageConfig": {
        "github.com/psanford/airquality": {
            "CommandLineFlags": [
                "-device=/dev/ttyS0",
                "-listen=:8080"
            ]
        }
    }
}
```

On the Pi Zero W the full PL011 UART (`/dev/ttyAMA0`) is used by Bluetooth, so
GPIO14/15 get the mini UART, `/dev/ttyS0`. That is fine at the sensor's 9600
baud. If you'd rather use the PL011, add `"BootloaderExtraLines":
["dtoverlay=disable-bt"]` and use `-device=/dev/ttyAMA0`.

## Flags

- `-device` serial device (default `/dev/ttyS0`)
- `-listen` HTTP listen address (default `:8080`)
- `-retention` how much history to keep (default `24h`)
- `-resolution` history bucket size (default `1m`)
