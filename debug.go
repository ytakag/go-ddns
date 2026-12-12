package main

import (
	"fmt"
)

func printHex(packet []byte) string {
	result := ""
	for i := 0; i < len(packet); i++ {
		result += fmt.Sprintf("%02X ", packet[i])
	}
	return result
}

func question(packet []byte) (all string, domainName string, qType string, qClass string, byteLength int) {
	var (
		domainParts  []string
		domainLength int
	)

	questionStart := packet

	for {
		length := int(questionStart[0])

		// Domain Name Variable bit + 1Byte Length
		byteLength += length + 1

		if length == 0 {
			break
		}

		questionStart = questionStart[1:]
		domainParts = append(domainParts, string(questionStart[:length]))
		questionStart = questionStart[length:]
	}

	for i := 0; i < len(domainParts); i++ {
		domainName += domainParts[i]
		if i < len(domainParts)-1 {
			domainName += "."
		}
	}

	// Domain Name Variable bit + 両端2Byte
	domainLength = len(domainName) + 2

	// Type 16bit
	qType = printHex(packet[domainLength : domainLength+2])

	// Class 16bit
	qClass = printHex(packet[domainLength+2 : domainLength+4])

	// All
	all = printHex(packet[:domainLength+4])

	// Type + Class
	byteLength += 4

	return
}

func printDNSPacket(packet []byte) {
	//
	// Header
	//
	fmt.Println("Header: ", printHex(packet[:12]))

	// Header ID (Packet Identifier) 16bit
	fmt.Println("Header - ID: ", printHex(packet[:2]))

	// Header QR (Query Response) 1bit
	fmt.Println("Header - QR: ", packet[2]&0x80>>7)

	// Header OPCODE (Operation Code) 4bit
	fmt.Println("Header - OPCODE: ", packet[2]&0x78>>3)

	// Header AA (Authoritative Answer) 1bit
	fmt.Println("Header - AA: ", packet[2]&0x04>>2)

	// Header TC (Truncated Messsage) 1bit
	fmt.Println("Header - TC: ", packet[2]&0x02>>1)

	// Header RD (Recursion Desired) 1bit
	fmt.Println("Header - RD: ", packet[2]&0x01)

	// Header RA (Recursion Available) 1bit
	fmt.Println("Header - RA: ", packet[3]&0x80>>7)

	// Header Z (Reserved for future use) 1bit
	fmt.Println("Header - Z: ", packet[3]&0x40>>6)

	// Header AD (Authentic Data) 1bit
	fmt.Println("Header - AD: ", packet[3]&0x20>>5)

	// Header CD (Checking Disabled) 1bit
	fmt.Println("Header - CD: ", packet[3]&0x10>>4)

	// Header RCODE (Response Code) 4bit
	fmt.Println("Header - RCODE: ", packet[3]&0x0F)

	// Header QDCOUNT (Question Count) 16bit
	fmt.Println("Header - QDCOUNT: ", packet[4:6])

	// Header ANCOUNT (Answer Count) 16bit
	fmt.Println("Header - ANCOUNT: ", packet[6:8])

	// Header NSCOUNT (Authority Count) 16bit
	fmt.Println("Header - NSCOUNT: ", packet[8:10])

	// Header ARCOUNT (Additional Count) 16bit
	fmt.Println("Header - ARCOUNT: ", packet[10:12])
	fmt.Println()

	//
	// Question
	//
	all, domainName, qType, qClass, qByteLength := question(packet[12:])
	fmt.Println("Question: ", all)

	// Question Domain Name Variable bit
	fmt.Println("Question - Domain Name: ", domainName)

	// Question Type 16bit
	fmt.Println("Question - Type: ", qType)

	// Question Class 16bit
	fmt.Println("Question - Class: ", qClass)
	fmt.Println()

	//
	// Answer ~ Additional
	//
	fmt.Println("Answer ~ Additional: ", printHex(packet[12+qByteLength:]))

	//
	// Authority
	//
	// fmt.Println("Authority: ", packet[20:24])

	//
	// Additional
	//
	// fmt.Println("Additional: ", packet[24:28])

	//
	// Data
	//
	// fmt.Println("Data: ", string(packet[28:]))
}
