package ddns

import (
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/ytakag/go-ddns/msg"
)

func DDNS(srcIP, domain, zoneYAMLPath string) error {
	fmt.Printf("Debug>> DDNS Packet from %s (%s)\n", srcIP, domain)

	data, err := os.ReadFile(zoneYAMLPath)
	if err != nil {
		return fmt.Errorf("DDNS (ReadFile)> %w", err)
	}

	var zone msg.Zonefile
	if err := yaml.Unmarshal(data, &zone); err != nil {
		return fmt.Errorf("DDNS (Unmarshal)> %w", err)
	}

	subDomain := zone.GetSubDomain(domain)
	//
	// ドメインのAレコードを更新
	//
	if rrsets, ok := zone.RRset[subDomain]; ok {
		for i, rr := range rrsets {
			if rr.Type == "A" {
				zone.RRset[subDomain][i].Value = []any{srcIP}
			}
		}
	} else {
		return fmt.Errorf("DDNS> %s is not found in zone file", domain)
	}

	// YAMLにシリアライズしてファイルに書き込む
	newData, err := yaml.MarshalWithOptions(zone, yaml.IndentSequence(true))
	if err != nil {
		return fmt.Errorf("DDNS (Marshal)> %w", err)
	}

	if err := os.WriteFile(zoneYAMLPath, newData, 0644); err != nil {
		return fmt.Errorf("DDNS (WriteFile)> %w", err)
	}

	return nil
}
