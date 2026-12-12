package msg

import (
	"encoding/binary"
	"fmt"
	"strings"
)

type Question struct {
	QNAMEORIGIN string
	QNAME       string
	QTYPE       uint16
	QCLASS      uint16
}

func NewQuestion() *Question {
	return &Question{}
}

func UnmarshalQuestion(p []byte, q *Question) error {
	var (
		domainParts  []string
		domainName   string
		domainLength int
		offset       int = 12
	)

	if len(p) < offset {
		return fmt.Errorf("UnmarshalQuestion> packet is too short")
	}

	question := p[offset:]

	for {
		if len(question) == 0 {
			return fmt.Errorf("UnmarshalQuestion> unexpected end of packet")
		}

		length := int(question[0])
		if length == 0 {
			break
		}

		if len(question) < length+1 {
			return fmt.Errorf("UnmarshalQuestion> invalid domain name length")
		}

		question = question[1:]
		domainParts = append(domainParts, string(question[:length]))
		question = question[length:]
	}

	for i := 0; i < len(domainParts); i++ {
		domainName += domainParts[i]
		if i < len(domainParts)-1 {
			domainName += "."
		}
	}

	domainLength = len(domainName) + 2 + offset

	if len(p) < domainLength+4 {
		return fmt.Errorf("UnmarshalQuestion> packet too short for QTYPE and QCLASS")
	}

	q.QNAMEORIGIN = domainName
	q.QNAME = strings.ToLower(domainName)
	q.QTYPE = binary.BigEndian.Uint16(p[domainLength : domainLength+2])
	q.QCLASS = binary.BigEndian.Uint16(p[domainLength+2 : domainLength+4])

	return nil
}
