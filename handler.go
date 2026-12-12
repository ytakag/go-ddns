package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/ytakag/go-ddns/msg"
)

func handleRequest(buffer []byte) ([]byte, error) {
	if debugMode {
		fmt.Println("DEBUG MODE:")
		printDNSPacket(buffer)
		return nil, nil
	}

	// 通常リクエストの処理
	return handleNormalRequest(buffer)
}

func handleNormalRequest(buffer []byte) ([]byte, error) {
	zone, err := msg.NewZonefile(zoneYAMLPath)
	if err != nil {
		return nil, err
	}

	resData, err := msg.NewDNSMsg(buffer, zone)
	if err != nil {
		return nil, fmt.Errorf("handleNormalRequest (NewDNSMsg)> %w", err)
	}

	return resData, nil
}

func isDDNSRequest(buf []byte) (isDDNS bool, domain string) {
	bufS := strings.TrimSpace(string(bytes.Trim(buf, "\x00")))

	for domain, key := range DDNS {
		hashValue := sha256.Sum256([]byte(key))
		hashValueS := fmt.Sprintf("%x", hashValue)

		if hashValueS == bufS {
			return true, domain
		}
	}
	return false, ""
}
