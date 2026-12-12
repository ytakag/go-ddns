package msg

import (
	"fmt"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

type Zonefile struct {
	Zone  string             `yaml:"zone"`
	RRset map[string][]RRset `yaml:"rrset"`
}

type RRset struct {
	Type  string `yaml:"type"`
	TTL   uint32 `yaml:"ttl"`
	Value []any  `yaml:"value"`
}

func NewZonefile(path string) (*Zonefile, error) {
	zone := &Zonefile{}

	err := zone.SetZonefile(path)
	if err != nil {
		return nil, err
	}

	return zone, nil
}

func (z *Zonefile) SetZonefile(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("SetZonefile (ReadFile)> %w", err)
	}

	err = yaml.Unmarshal(file, z)
	if err != nil {
		return fmt.Errorf("SetZonefile (Unmarshal)> %w", err)
	}

	z.AddZoneToRelativeDomains()

	return nil
}

func (z *Zonefile) AddZoneToRelativeDomains() {
	var newDomain string

	for subDomain, rrset := range z.RRset {
		if strings.HasSuffix(subDomain, z.Zone) {
			continue
		}

		// FQDNの場合の処理
		if strings.HasSuffix(subDomain, ".") {
			delete(z.RRset, subDomain)
			subDomain = strings.TrimSuffix(subDomain, ".")
			z.RRset[subDomain] = rrset

			continue
		}

		if subDomain == "" {
			newDomain = z.Zone
		} else {
			newDomain = subDomain + "." + z.Zone
		}

		z.RRset[newDomain] = rrset
		delete(z.RRset, subDomain)
	}
}

func convRRType(qtype string) uint16 {
	switch qtype {
	case "A":
		return TYPE_A
	case "NS":
		return TYPE_NS
	case "SOA":
		return TYPE_SOA
	case "TXT":
		return TYPE_TXT
	default:
		return 0
	}
}

func (z *Zonefile) getResponseRRset(qname string, qtype uint16) (resultRRset *Zonefile, err error) {
	resultRRset = &Zonefile{
		Zone:  z.Zone,
		RRset: make(map[string][]RRset), // RRsetの初期化
	}
	found := false

	for fqdn, rrset := range z.RRset {
		// qnameがfqdnと完全一致するか、またはサフィックスとして持つかを確認
		if fqdn == qname {
			found = true
			var filteredRRset []RRset

			// RRset内のqtypeと一致するレコードのみを追加
			for _, rr := range rrset {
				if convRRType(rr.Type) == qtype {
					filteredRRset = append(filteredRRset, rr)
				}
			}

			// filteredRRsetが空でない場合に結果に追加
			if len(filteredRRset) > 0 {
				resultRRset.RRset[fqdn] = filteredRRset
			}
		}
	}

	if !found {
		return nil, fmt.Errorf("getResponseRRset> qname '%s' not found", qname)
	}

	return resultRRset, nil
}

func (z *Zonefile) GetSubDomain(domain string) string {
	if domain == z.Zone {
		return ""
	}

	return domain[:len(domain)-len(z.Zone)-1]
}

func (z *Zonefile) GetRecordValueFQDN(RRdomain, RRtype string) []string {
	var values []string

	if rrset, ok := z.RRset[RRdomain]; ok {
		for _, rr := range rrset {
			if rr.Type == RRtype {
				for _, v := range rr.Value {
					if str, ok := v.(string); ok {
						values = append(values, str)
					}
				}
				return values
			}
		}
	}

	return nil
}

func (z *Zonefile) GetRecordValueSUB(RRdomain, RRtype string) []string {
	var values []string

	RRdomain = z.GetSubDomain(RRdomain)

	if rrset, ok := z.RRset[RRdomain]; ok {
		for _, rr := range rrset {
			if rr.Type == RRtype {
				for _, v := range rr.Value {
					if str, ok := v.(string); ok {
						values = append(values, str)
					}
				}
				return values
			}
		}
	}

	return nil
}
