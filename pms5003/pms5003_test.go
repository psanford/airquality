package pms5003

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"testing"
)

func dataFrame(vals [13]uint16) []byte {
	b := []byte{startByte1, startByte2, 0, dataFrameLen}
	for _, v := range vals {
		b = binary.BigEndian.AppendUint16(b, v)
	}
	var sum uint16
	for _, c := range b {
		sum += uint16(c)
	}
	return binary.BigEndian.AppendUint16(b, sum)
}

func TestReadFrame(t *testing.T) {
	vals := [13]uint16{1, 2, 3, 4, 5, 6, 700, 600, 500, 400, 300, 200, 0}

	ack := []byte{0x42, 0x4d, 0x00, 0x04, 0xe1, 0x01, 0x01, 0x75}

	var buf bytes.Buffer
	buf.Write([]byte{0x00, 0x42, 0x13})
	buf.Write(ack)
	buf.Write(dataFrame(vals))

	r, err := ReadFrame(bufio.NewReader(&buf))
	if err != nil {
		t.Fatal(err)
	}

	got := [12]uint16{
		r.PM1_0CF1, r.PM2_5CF1, r.PM10CF1,
		r.PM1_0Atm, r.PM2_5Atm, r.PM10Atm,
		r.Count0_3um, r.Count0_5um, r.Count1_0um,
		r.Count2_5um, r.Count5_0um, r.Count10um,
	}
	if [12]uint16(vals[:12]) != got {
		t.Fatalf("got %v want %v", got, vals[:12])
	}
}

func TestReadFrameBadChecksum(t *testing.T) {
	f := dataFrame([13]uint16{1, 2, 3})
	f[len(f)-1]++

	_, err := ReadFrame(bufio.NewReader(bytes.NewReader(f)))
	if !errors.Is(err, ErrChecksum) {
		t.Fatalf("expected checksum err, got %v", err)
	}
}

func TestCommand(t *testing.T) {
	got := Command(0xe1, 0x00, 0x01)
	want := []byte{0x42, 0x4d, 0xe1, 0x00, 0x01, 0x01, 0x71}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x want %x", got, want)
	}
}
