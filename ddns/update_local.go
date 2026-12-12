package ddns

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/ytakag/go-ddns/msg"
)

func UpdateLocal(parentZone, zoneYAMLPath string) error {
	var zone msg.Zonefile

	data, err := os.ReadFile(zoneYAMLPath)
	if err != nil {
		return fmt.Errorf("UpdateLocal (ReadFile)> %w", err)
	}

	if err := yaml.Unmarshal(data, &zone); err != nil {
		return fmt.Errorf("UpdateLocal (Unmarshal)> %w", err)
	}

	rdata := zone.GetRecordValueSUB(zone.Zone, "SOA")
	if len(rdata) == 0 {
		return fmt.Errorf("UpdateLocal (GetRecordValueSUB)> SOA record not found")
	}

	mname := rdata[0]

	// 親ゾーンのレコードを参照
	r := &net.Resolver{
		PreferGo: true, // Goの名前解決を優先
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			// 指定されたDNSサーバーを利用
			d := net.Dialer{
				Timeout: 5 * time.Second, // タイムアウト設定
			}
			return d.DialContext(ctx, "udp", parentZone)
		},
	}

	fmt.Println("Debug>> UpdateLocal> Lookup to", parentZone, mname, "A, AAAA")

	addr, err := r.LookupHost(context.Background(), mname)
	if err != nil {
		return fmt.Errorf("UpdateLocal (LookupHost)> %w", err)
	}

	fmt.Println("Debug>> UpdateLocal> Answer:", addr)

	// ドメインのAレコードを更新
	if rrsets, ok := zone.RRset[""]; ok {
		for i, rr := range rrsets {
			if rr.Type == "A" {
				zone.RRset[""][i].Value = []any{addr[0]}
			}
		}
	}

	// YAMLにシリアライズしてファイルに書き込む
	newData, err := yaml.MarshalWithOptions(zone, yaml.IndentSequence(true))
	if err != nil {
		return fmt.Errorf("UpdateLocal (MarshalWithOptions)> %w", err)
	}

	if err := os.WriteFile(zoneYAMLPath, newData, 0644); err != nil {
		return fmt.Errorf("UpdateLocal (WriteFile)> %w", err)
	}

	return nil
}
