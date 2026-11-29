// Package pms5003 reads particulate matter measurements from a Plantower
// PMS5003 sensor over a serial port.
package pms5003

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/sys/unix"
)

const (
	startByte1 = 0x42
	startByte2 = 0x4d

	dataFrameLen = 28
)

var ErrChecksum = errors.New("pms5003: checksum mismatch")

type Reading struct {
	Time time.Time `json:"time"`

	// Concentrations in ug/m3 using CF=1 (standard particle) calibration.
	PM1_0CF1 uint16 `json:"pm1_0_cf1"`
	PM2_5CF1 uint16 `json:"pm2_5_cf1"`
	PM10CF1  uint16 `json:"pm10_cf1"`

	// Concentrations in ug/m3 under atmospheric environment.
	PM1_0Atm uint16 `json:"pm1_0_atm"`
	PM2_5Atm uint16 `json:"pm2_5_atm"`
	PM10Atm  uint16 `json:"pm10_atm"`

	// Number of particles with diameter beyond the given size in 0.1L of air.
	Count0_3um uint16 `json:"count_0_3um"`
	Count0_5um uint16 `json:"count_0_5um"`
	Count1_0um uint16 `json:"count_1_0um"`
	Count2_5um uint16 `json:"count_2_5um"`
	Count5_0um uint16 `json:"count_5_0um"`
	Count10um  uint16 `json:"count_10um"`
}

type Sensor struct {
	f  *os.File
	br *bufio.Reader
}

// Open opens the serial device, configures it for 9600 8N1 and puts
// the sensor into active mode.
func Open(device string) (*Sensor, error) {
	f, err := os.OpenFile(device, os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, err
	}

	err = configureSerial(int(f.Fd()))
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("configure serial %s: %w", device, err)
	}

	s := &Sensor{
		f:  f,
		br: bufio.NewReader(f),
	}

	_, err = f.Write(Command(0xe1, 0x00, 0x01))
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("set active mode: %w", err)
	}

	return s, nil
}

func (s *Sensor) Close() error {
	return s.f.Close()
}

// Read blocks until the next data frame is received from the sensor.
func (s *Sensor) Read() (*Reading, error) {
	return ReadFrame(s.br)
}

func configureSerial(fd int) error {
	t, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return err
	}

	t.Iflag = 0
	t.Oflag = 0
	t.Lflag = 0
	t.Cflag = unix.CS8 | unix.CREAD | unix.CLOCAL | unix.B9600
	t.Ispeed = unix.B9600
	t.Ospeed = unix.B9600
	t.Cc[unix.VMIN] = 1
	t.Cc[unix.VTIME] = 0

	err = unix.IoctlSetTermios(fd, unix.TCSETS, t)
	if err != nil {
		return err
	}

	return unix.IoctlSetInt(fd, unix.TCFLSH, unix.TCIFLUSH)
}

// Command builds a host-to-sensor command frame.
func Command(cmd, dataH, dataL byte) []byte {
	b := []byte{startByte1, startByte2, cmd, dataH, dataL, 0, 0}
	var sum uint16
	for _, c := range b[:5] {
		sum += uint16(c)
	}
	binary.BigEndian.PutUint16(b[5:], sum)
	return b
}

// ReadFrame reads from r until it finds a valid data frame. Frames that are
// not data frames (such as command acknowledgements) are skipped.
func ReadFrame(r *bufio.Reader) (*Reading, error) {
	for {
		b, err := r.ReadByte()
		if err != nil {
			return nil, err
		}
		if b != startByte1 {
			continue
		}

		b, err = r.ReadByte()
		if err != nil {
			return nil, err
		}
		if b != startByte2 {
			r.UnreadByte()
			continue
		}

		var lenBuf [2]byte
		_, err = io.ReadFull(r, lenBuf[:])
		if err != nil {
			return nil, err
		}
		frameLen := binary.BigEndian.Uint16(lenBuf[:])
		if frameLen < 2 || frameLen > 64 {
			continue
		}

		body := make([]byte, frameLen)
		_, err = io.ReadFull(r, body)
		if err != nil {
			return nil, err
		}

		sum := uint16(startByte1) + uint16(startByte2) + uint16(lenBuf[0]) + uint16(lenBuf[1])
		for _, c := range body[:len(body)-2] {
			sum += uint16(c)
		}
		if sum != binary.BigEndian.Uint16(body[len(body)-2:]) {
			return nil, ErrChecksum
		}

		if frameLen != dataFrameLen {
			continue
		}

		var d [13]uint16
		for i := range d {
			d[i] = binary.BigEndian.Uint16(body[i*2:])
		}

		return &Reading{
			Time:       time.Now(),
			PM1_0CF1:   d[0],
			PM2_5CF1:   d[1],
			PM10CF1:    d[2],
			PM1_0Atm:   d[3],
			PM2_5Atm:   d[4],
			PM10Atm:    d[5],
			Count0_3um: d[6],
			Count0_5um: d[7],
			Count1_0um: d[8],
			Count2_5um: d[9],
			Count5_0um: d[10],
			Count10um:  d[11],
		}, nil
	}
}
