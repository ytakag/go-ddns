package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/ytakag/go-ddns/ddns"
)

type config struct {
	ListenIP     string            `yaml:"listenIP"`
	ListenPort   string            `yaml:"listenPort"`
	ZoneYAMLPath string            `yaml:"zoneFilePath"`
	DDNS         map[string]string `yaml:"ddns,omitempty"`
}

var (
	configPath string
	debugMode  bool

	listenIP     string
	listenPort   string
	zoneYAMLPath string
	DDNS         map[string]string

	ClientAddr string
)

const (
	bufferSize          = 512
	localUpdateInterval = 1
)

func init() {
	flag.StringVar(&configPath, "config", "./config.yaml", "path to the config file")
	flag.BoolVar(&debugMode, "debug", false, "enable debug mode")
	flag.Parse()

	_, err := loadConfig(configPath)
	if err != nil {
		fmt.Println("Error>>", err)
		os.Exit(1)
	}
}

func loadConfig(path string) (*config, error) {
	var cfg config

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("loadConfig (ReadFile)> %w", err)
	}

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("loadConfig (Unmarshal)> %w", err)
	}

	listenIP = cfg.ListenIP
	listenPort = cfg.ListenPort
	zoneYAMLPath = cfg.ZoneYAMLPath
	DDNS = cfg.DDNS

	return &cfg, nil
}

func main() {
	if listenIP == "" || listenPort == "" || zoneYAMLPath == "" {
		fmt.Println("Error>> Invalid config file")
		return
	}

	addr, err := net.ResolveUDPAddr("udp", listenIP+":"+listenPort)
	if err != nil {
		fmt.Println("Error>> main (ResolveUDPAddr)>", err)
		return
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("Error>> main (ListenUDP)>", err)
		return
	}
	defer conn.Close()

	fmt.Printf("Debug>> Listening on %s:%s\n", listenIP, listenPort)

	// UpdateLocalを1分ごとに実行
	go func() {
		ticker := time.NewTicker(localUpdateInterval * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				if val, exist := DDNS["parentZone"]; exist && val != "" {
					err := ddns.UpdateLocal(DDNS["parentZone"], zoneYAMLPath)
					if err != nil {
						fmt.Println("Error>>", err)
					}
				}
			}
		}
	}()

	for {
		buffer := make([]byte, bufferSize)

		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("Error>> main (ReadFromUDP)>", err)
			continue
		}

		ClientAddr = clientAddr.IP.String()

		// DDNSリクエスト判定
		if isDDNS, domain := isDDNSRequest(buffer); isDDNS {
			err := ddns.DDNS(ClientAddr, domain, zoneYAMLPath)
			if err != nil {
				fmt.Println("Error>>", err)
			}
			continue
		}

		response, err := handleRequest(buffer[:n])
		if err != nil {
			fmt.Println("Error>>", err)
			continue
		}

		if response != nil {
			if _, err := conn.WriteToUDP(response, clientAddr); err != nil {
				fmt.Println("Error>> main (WriteToUDP)>", err)
			}
		}
	}
}
