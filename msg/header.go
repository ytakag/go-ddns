package msg

import (
	"encoding/binary"
	"fmt"
)

type Header struct {
	ID      uint16
	QR      uint8
	Opcode  uint8
	AA      uint8
	TC      uint8
	RD      uint8
	RA      uint8
	Z       uint8
	AD      uint8
	CD      uint8
	RCODE   uint8
	QDCOUNT uint16
	ANCOUNT uint16
	NSCOUNT uint16
	ARCOUNT uint16
}

func NewHeader() *Header {
	return &Header{}
}

func UnmarshalHeader(p []byte, h *Header) error {
	if len(p) < 12 {
		return fmt.Errorf("UnmarshalHeader> packet is too short")
	}

	header := p[:12]

	h.ID = binary.BigEndian.Uint16(header[:2])
	h.QR = header[2] & 0x80 >> 7
	h.Opcode = header[2] & 0x78 >> 3
	h.AA = header[2] & 0x04 >> 2
	h.TC = header[2] & 0x02 >> 1
	h.RD = header[2] & 0x01
	h.RA = header[3] & 0x80 >> 7
	h.Z = header[3] & 0x40 >> 6
	h.AD = header[3] & 0x20 >> 5
	h.CD = header[3] & 0x10 >> 4
	h.RCODE = header[3] & 0x0F
	h.QDCOUNT = binary.BigEndian.Uint16(header[4:6])
	h.ANCOUNT = binary.BigEndian.Uint16(header[6:8])
	h.NSCOUNT = binary.BigEndian.Uint16(header[8:10])
	h.ARCOUNT = binary.BigEndian.Uint16(header[10:12])

	return nil
}

func GenerateDNSHeader(req *DNSRequest, res *DNSResponse, z *Zonefile) {
	res.Header.ID = req.Header.ID
	res.Header.QR = 1
	res.Header.Opcode = 0
	res.Header.AA = 1
	res.Header.TC = 0
	res.Header.RD = 0
	res.Header.RA = 0
	res.Header.Z = 0
	res.Header.AD = 0
	res.Header.CD = 0
	res.Header.RCODE = 0
	res.Header.QDCOUNT = 1
	res.Header.ANCOUNT = 1
	res.Header.NSCOUNT = 0
	res.Header.ARCOUNT = 0
}
