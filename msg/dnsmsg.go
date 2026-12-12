package msg

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
)

type DNSRequest struct {
	Header   Header
	Question Question
}

type DNSResponse struct {
	Header     Header
	Question   Question
	Answer     []DNSResponseRRset
	Authority  []DNSResponseRRset
	Additional []DNSResponseRRset

	// Byte
	ByteHeader     []byte
	ByteQuestion   []byte
	ByteAnswer     []byte
	ByteAuthority  []byte
	ByteAdditional []byte
}

type DNSResponseRRset struct {
	NAME     string
	TYPE     uint16
	CLASS    uint16
	TTL      uint32
	RDLENGTH uint16
	RDATA    string

	// SOA
	RDATASOA SOA
}

type SOA struct {
	MNAME   string
	RNAME   string
	SERIAL  uint32
	REFRESH uint32
	RETRY   uint32
	EXPIRE  uint32
	MINIMUM uint32
}

const (
	// TYPE
	TYPE_A   uint16 = 1
	TYPE_NS  uint16 = 2
	TYPE_SOA uint16 = 6
	TYPE_TXT uint16 = 16

	// RCODE
	RCODE_NOERROR  uint8 = 0
	RCODE_FORMERR  uint8 = 1
	RCODE_SERVFAIL uint8 = 2
	RCODE_NXDOMAIN uint8 = 3
	RCODE_NOTIMP   uint8 = 4
	RCODE_REFUSED  uint8 = 5
)

func NewDNSMsg(p []byte, z *Zonefile) (responseData []byte, err error) {
	req := &DNSRequest{}
	err = UnmarshalHeader(p, &req.Header)
	if err != nil {
		return nil, err
	}

	err = UnmarshalQuestion(p, &req.Question)
	if err != nil {
		return nil, err
	}

	res, err := GenerateDNSResponse(req, z)
	if err != nil {
		return nil, err
	}

	responseData = append(res.ByteHeader, res.ByteQuestion...)
	responseData = append(responseData, res.ByteAnswer...)
	responseData = append(responseData, res.ByteAuthority...)
	responseData = append(responseData, res.ByteAdditional...)

	return responseData, nil
}

func GenerateDNSResponse(req *DNSRequest, z *Zonefile) (*DNSResponse, error) {
	res := &DNSResponse{}

	res.Question = req.Question

	resultres, status, err := SelectResponseRecord(req, res, z)
	if err != nil {
		return nil, err
	}

	fmt.Println("Debug>> Response Answer\t\t: ", resultres.Answer)
	fmt.Println("Debug>> Response Authority\t: ", resultres.Authority)
	fmt.Println("Debug>> Response Additional\t: ", resultres.Additional)
	fmt.Println("")

	generateResDNSHeader(req, resultres, z, status)
	resultres.convByteHeader()
	resultres.convByteQuestion()
	resultres.convByteRecord()

	return res, nil
}

func SelectResponseRecord(req *DNSRequest, res *DNSResponse, z *Zonefile) (*DNSResponse, uint8, error) {
	qname := req.Question.QNAME
	qtype := req.Question.QTYPE

	if isAuthority(qname, z) {
		if qn, qt := isFindZonefile(qname, qtype, z); qn && qt {
			// [Answerセクション] レコードを返す
			resZ, err := z.getResponseRRset(qname, qtype)
			if err != nil {
				return nil, RCODE_REFUSED, err
			}

			soaIndex := z.getSOAindex()

			// SOAレコードの場合はRDATASOA構造体に格納
			if qtype == TYPE_SOA {
				res.Answer = append(res.Answer, DNSResponseRRset{
					NAME:  qname,
					CLASS: req.Question.QCLASS,
					TYPE:  convRRType(resZ.RRset[qname][soaIndex].Type),
					TTL:   resZ.RRset[qname][0].TTL,
					RDATASOA: SOA{
						MNAME:   resZ.RRset[qname][soaIndex].Value[0].(string),
						RNAME:   resZ.RRset[qname][soaIndex].Value[1].(string),
						SERIAL:  uint32(resZ.RRset[qname][soaIndex].Value[2].(uint64)),
						REFRESH: uint32(resZ.RRset[qname][soaIndex].Value[3].(uint64)),
						RETRY:   uint32(resZ.RRset[qname][soaIndex].Value[4].(uint64)),
						EXPIRE:  uint32(resZ.RRset[qname][soaIndex].Value[5].(uint64)),
						MINIMUM: uint32(resZ.RRset[qname][soaIndex].Value[6].(uint64)),
					},
				})

				return res, RCODE_NOERROR, nil
			}

			// NSレコードの場合はAdditionalセクションに追加
			if qtype == TYPE_NS {
				for _, rr := range resZ.RRset[qname] {
					for _, value := range rr.Value {
						// Glueレコードを追加
						glueRecords := z.GetRecordValueFQDN(value.(string), "A")

						for _, glue := range glueRecords {
							glueRR := DNSResponseRRset{
								NAME:  value.(string),
								TYPE:  TYPE_A,
								CLASS: req.Question.QCLASS,
								TTL:   rr.TTL,
								RDATA: glue,
							}
							res.Additional = append(res.Additional, glueRR)
						}
					}
				}
			}

			for fqdn, rrset := range resZ.RRset {
				for _, rr := range rrset {
					for _, value := range rr.Value {
						// 複数のAnswerセクションに対応するため、Answerを追加
						answer := DNSResponseRRset{
							NAME:  fqdn,
							TYPE:  convRRType(rr.Type), // レコードタイプを変換
							CLASS: req.Question.QCLASS, // クラスを設定
							TTL:   rr.TTL,              // TTLを設定
							// RDLENGTH: uint16(len(value.(string))), // RDATAの長さを設定
						}

						switch v := value.(type) {
						case string:
							answer.RDATA = v
						case float64:
							// 数値の場合は文字列に変換
							answer.RDATA = fmt.Sprintf("%v", v)
						}

						// Answerリストに追加
						res.Answer = append(res.Answer, answer)
					}
				}
			}
		} else {
			// [Authorityセクション] SOAレコードを返す
			resZ, err := z.getResponseRRset(z.Zone, TYPE_SOA)
			if err != nil {
				return nil, RCODE_REFUSED, err
			}

			soaIndex := z.getSOAindex()

			res.Authority = append(res.Authority, DNSResponseRRset{
				NAME:  resZ.Zone,
				CLASS: req.Question.QCLASS,
				TYPE:  convRRType(resZ.RRset[resZ.Zone][soaIndex].Type),
				TTL:   resZ.RRset[resZ.Zone][soaIndex].TTL,
				RDATASOA: SOA{
					MNAME:   resZ.RRset[resZ.Zone][soaIndex].Value[0].(string),
					RNAME:   resZ.RRset[resZ.Zone][soaIndex].Value[1].(string),
					SERIAL:  uint32(resZ.RRset[resZ.Zone][soaIndex].Value[2].(uint64)),
					REFRESH: uint32(resZ.RRset[resZ.Zone][soaIndex].Value[3].(uint64)),
					RETRY:   uint32(resZ.RRset[resZ.Zone][soaIndex].Value[4].(uint64)),
					EXPIRE:  uint32(resZ.RRset[resZ.Zone][soaIndex].Value[5].(uint64)),
					MINIMUM: uint32(resZ.RRset[resZ.Zone][soaIndex].Value[6].(uint64)),
				},
			})

			if na, _ := isFindZonefile(qname, qtype, z); na {
				return res, RCODE_NOERROR, nil
			} else {
				return res, RCODE_NXDOMAIN, nil
			}
		}
	} else if deleg, domain := isDelegation(qname, z); deleg {
		// [Authority/Additionalセクション] NS・Glueレコードを返す
		resZ, err := z.getResponseRRset(domain, TYPE_NS)
		if err != nil {
			return nil, RCODE_REFUSED, err
		}

		valCount := len(resZ.RRset[domain][0].Value)

		for i := 0; i < valCount; i++ {
			authority := DNSResponseRRset{
				NAME:  domain,
				TYPE:  convRRType(resZ.RRset[domain][0].Type),
				CLASS: req.Question.QCLASS,
				TTL:   resZ.RRset[domain][0].TTL,
				// RDLENGTH: // Set RDLENGTH if needed
				RDATA: resZ.RRset[domain][0].Value[i].(string),
			}
			res.Authority = append(res.Authority, authority)

			// AdditionalセクションにGlueレコードを追加
			resZ, err := z.getResponseRRset(resZ.RRset[domain][0].Value[i].(string), TYPE_A)
			if err != nil {
				return nil, RCODE_REFUSED, err
			}

			for fqdn, rrset := range resZ.RRset {
				for _, rr := range rrset {
					for _, value := range rr.Value {
						answer := DNSResponseRRset{
							NAME:  fqdn,
							TYPE:  convRRType(rr.Type),
							CLASS: req.Question.QCLASS,
							TTL:   rr.TTL,
							// RDLENGTH: // Set RDLENGTH if needed
							RDATA: value.(string),
						}
						additional := DNSResponseRRset{
							NAME:  answer.NAME,
							TYPE:  answer.TYPE,
							CLASS: answer.CLASS,
							TTL:   answer.TTL,
							RDATA: answer.RDATA,
						}
						res.Additional = append(res.Additional, additional)
					}
				}
			}
		}
	} else {
		// [] 権威も委任もしていない場合
		return res, RCODE_REFUSED, nil
	}

	return res, RCODE_NOERROR, nil
}

// 自身のゾーンであるかを確認
func isAuthority(qname string, z *Zonefile) bool {
	isDeleg, _ := isDelegation(qname, z)
	if (z.Zone == qname || strings.HasSuffix(qname, "."+z.Zone)) && !isDeleg {
		return true
	}

	return false
}

// レコードが存在するかを確認
func isFindZonefile(qname string, qtype uint16, z *Zonefile) (na, ty bool) {
	na, ty = false, false
	var rrtype uint16

	for fqdn, rrset := range z.RRset {
		for _, rr := range rrset {
			if fqdn == qname {
				na = true

				rrtype = convRRType(rr.Type)

				if qtype == rrtype {
					ty = true
				}
			}
		}
	}

	return
}

// 委任されているかを確認
func isDelegation(qname string, z *Zonefile) (bool, string) {
	var delegationDomain []string

	// 委任ドメインレコードを検索
	for fqdn, rrset := range z.RRset {
		for _, rr := range rrset {
			if rr.Type == "NS" && fqdn != z.Zone {
				delegationDomain = append(delegationDomain, fqdn)
			}
		}
	}

	for _, domain := range delegationDomain {
		if qname == domain || strings.HasSuffix(qname, "."+domain) {
			return true, domain
		}
	}
	return false, ""
}

func generateResDNSHeader(req *DNSRequest, res *DNSResponse, z *Zonefile, status uint8) {
	ancount, nscount, arcount := func() (ancount int, nscount int, arcount int) {
		if len(res.Answer) != 0 {
			if res.Answer[0].TYPE == TYPE_SOA {
				ancount = 1
			} else {
				ancount = len(res.Answer)
			}
		}

		if len(res.Authority) != 0 {
			if res.Authority[0].TYPE == TYPE_SOA {
				nscount = 1
			} else {
				nscount = len(res.Authority)
			}
		}

		if len(res.Additional) != 0 {
			arcount = len(res.Additional)
		}

		return
	}()

	aa := func(qname string, z *Zonefile) uint8 {
		if isAuthority(qname, z) {
			return 1
		}
		return 0
	}(req.Question.QNAME, z)

	res.Header.ID = req.Header.ID
	res.Header.QR = 1
	res.Header.Opcode = 0
	res.Header.AA = aa // 権威ある応答であるか
	res.Header.TC = 0  // 応答の一部が切り捨てられたか (TCPフォールバック)
	res.Header.RD = req.Header.RD
	res.Header.RA = 0 // 再帰問い合わせが利用可能か
	res.Header.Z = 0
	res.Header.AD = 0
	res.Header.CD = req.Header.CD // DNSSEC検証

	// RCODE
	// 0 (NOERROR)  : エラー無し
	// 1 (FORMERR)  : フォーマットエラー　... ネームサーバーは問い合わせを解釈できなかった
	// 2 (SERVFAIL) : サーバー障害　　　　... ネームサーバーは、サーバー側の問題でこの問い合わせを処理できなかった
	// 3 (NXDOMAIN) : ドメイン名不在　　　... 権威ネームサーバーからの応答でのみ意味を持つ。このコードは、問い合わせで参照されたドメイン名が存在しなかったことを提示する
	// 4 (NOTIMP)   : 未実装　　　　　　　... ネームサーバーはリクエストされた種別の問い合わせをサポートしていない
	// 5 (REFUSED)  : 問い合わせ拒否　　　... ネームサーバーは、ポリシーによる理由で指定された処理の実行を拒否する。例えば、ネームサーバーは特定のリクエスト発行者には情報を提供したくないと望むかもしれない。あるいはネームサーバーは特定のデータに関する特定の処理(例えばゾーン転送)を実行したくないと望むかもしれない
	res.Header.RCODE = status
	res.Header.QDCOUNT = 1
	res.Header.ANCOUNT = uint16(ancount)
	res.Header.NSCOUNT = uint16(nscount)
	res.Header.ARCOUNT = uint16(arcount)
}

//
// convert Byte Header
//

func (r *DNSResponse) convByteHeader() {
	// バッファにヘッダーを格納
	buf := new(bytes.Buffer)

	// ID (16ビット)
	binary.Write(buf, binary.BigEndian, r.Header.ID)

	// Flags (16ビット)
	flags := (uint16(r.Header.QR) << 15) |
		(uint16(r.Header.Opcode) << 11) |
		(uint16(r.Header.AA) << 10) |
		(uint16(r.Header.TC) << 9) |
		(uint16(r.Header.RD) << 8) |
		(uint16(r.Header.RA) << 7) |
		(uint16(r.Header.Z) << 6) |
		(uint16(r.Header.AD) << 5) |
		(uint16(r.Header.CD) << 4) |
		uint16(r.Header.RCODE)
	binary.Write(buf, binary.BigEndian, flags)

	// QDCOUNT, ANCOUNT, NSCOUNT, ARCOUNT (それぞれ16ビット)
	binary.Write(buf, binary.BigEndian, r.Header.QDCOUNT)
	binary.Write(buf, binary.BigEndian, r.Header.ANCOUNT)
	binary.Write(buf, binary.BigEndian, r.Header.NSCOUNT)
	binary.Write(buf, binary.BigEndian, r.Header.ARCOUNT)

	// 結果を ByteHeader に格納
	r.ByteHeader = buf.Bytes()
}

//
// convert Byte Question
//

func (r *DNSResponse) convByteQuestion() {
	buf := new(bytes.Buffer)

	buf.Write(encodeDomainName(r.Question.QNAMEORIGIN)) // QNAME
	buf.Write(uint16ToBytes(r.Question.QTYPE))          // QTYPE
	buf.Write(uint16ToBytes(r.Question.QCLASS))         // QCLASS

	// 結果を ByteQuestion に格納
	r.ByteQuestion = buf.Bytes()
}

//
// convert Byte Record
//

func (r *DNSResponse) convByteRecord() {
	// Answer Section
	// Process Answer Section
	for _, answer := range r.Answer {
		switch answer.TYPE {
		case TYPE_A:
			r.ByteAnswer = append(r.ByteAnswer, convByteRecordA(answer)...)
		case TYPE_NS:
			r.ByteAnswer = append(r.ByteAnswer, convByteRecordNS(answer)...)
		case TYPE_SOA:
			r.ByteAnswer = append(r.ByteAnswer, convByteRecordSOA(answer)...)
		case TYPE_TXT:
			r.ByteAnswer = append(r.ByteAnswer, convByteRecordTXT(answer)...)
		}
	}

	// Process Authority Section
	for _, authority := range r.Authority {
		switch authority.TYPE {
		case TYPE_A:
			r.ByteAuthority = append(r.ByteAuthority, convByteRecordA(authority)...)
		case TYPE_NS:
			r.ByteAuthority = append(r.ByteAuthority, convByteRecordNS(authority)...)
		case TYPE_SOA:
			r.ByteAuthority = append(r.ByteAuthority, convByteRecordSOA(authority)...)
		}
	}

	// Process Additional Section
	for _, additional := range r.Additional {
		switch additional.TYPE {
		case TYPE_A:
			r.ByteAdditional = append(r.ByteAdditional, convByteRecordA(additional)...)
		case TYPE_NS:
			r.ByteAdditional = append(r.ByteAdditional, convByteRecordNS(additional)...)
		case TYPE_SOA:
			r.ByteAdditional = append(r.ByteAdditional, convByteRecordSOA(additional)...)
		}
	}
}

// encodeDomainName converts a domain name to DNS label format (e.g., "www.example.com" -> "\x03www\x07example\x03com\x00")
func encodeDomainName(name string) []byte {
	var buf bytes.Buffer
	labels := strings.Split(name, ".")
	for _, label := range labels {
		buf.WriteByte(byte(len(label)))
		buf.WriteString(label)
	}
	buf.WriteByte(0) // End of domain name
	return buf.Bytes()
}

func convByteRecordA(answer DNSResponseRRset) []byte {
	var buf bytes.Buffer

	buf.Write(encodeDomainName(answer.NAME))   // NAME
	buf.Write(uint16ToBytes(answer.TYPE))      // TYPE
	buf.Write(uint16ToBytes(answer.CLASS))     // CLASS
	buf.Write(uint32ToBytes(answer.TTL))       // TTL
	buf.Write(uint16ToBytes(uint16(4)))        // RDLENGTH
	buf.Write(net.ParseIP(answer.RDATA).To4()) // RDATA

	return buf.Bytes()
}

func convByteRecordNS(r DNSResponseRRset) []byte {
	var buf bytes.Buffer

	buf.Write(encodeDomainName(r.NAME))
	buf.Write(uint16ToBytes(r.TYPE))
	buf.Write(uint16ToBytes(r.CLASS))
	buf.Write(uint32ToBytes(r.TTL))
	nsRDATA := encodeDomainName(r.RDATA)
	buf.Write(uint16ToBytes(uint16(len(nsRDATA))))
	buf.Write(nsRDATA)

	return buf.Bytes()
}

func convByteRecordSOA(r DNSResponseRRset) []byte {
	var buf bytes.Buffer

	// ドメイン名と基本情報を書き込む
	buf.Write(encodeDomainName(r.NAME))
	binary.Write(&buf, binary.BigEndian, r.TYPE)
	binary.Write(&buf, binary.BigEndian, r.CLASS)
	binary.Write(&buf, binary.BigEndian, r.TTL)

	// SOAレコード固有のフィールドをエンコード
	mname := encodeDomainName(r.RDATASOA.MNAME)
	rname := encodeDomainName(r.RDATASOA.RNAME)

	// RDLENGTHを計算し書き込む
	rdLength := len(mname) + len(rname) + 20 // 各固定長フィールドは4バイト
	binary.Write(&buf, binary.BigEndian, uint16(rdLength))

	// SOAフィールドのデータを書き込む
	buf.Write(mname)
	buf.Write(rname)
	binary.Write(&buf, binary.BigEndian, r.RDATASOA.SERIAL)
	binary.Write(&buf, binary.BigEndian, r.RDATASOA.REFRESH)
	binary.Write(&buf, binary.BigEndian, r.RDATASOA.RETRY)
	binary.Write(&buf, binary.BigEndian, r.RDATASOA.EXPIRE)
	binary.Write(&buf, binary.BigEndian, r.RDATASOA.MINIMUM)

	return buf.Bytes()
}

func convByteRecordTXT(r DNSResponseRRset) []byte {
	var buf bytes.Buffer

	buf.Write(encodeDomainName(r.NAME))
	buf.Write(uint16ToBytes(r.TYPE))
	buf.Write(uint16ToBytes(r.CLASS))
	buf.Write(uint32ToBytes(r.TTL))
	txtRDATA := []byte(r.RDATA)
	buf.Write(uint16ToBytes(uint16(len(txtRDATA) + 1)))
	buf.Write([]byte{byte(len(txtRDATA))})
	buf.Write(txtRDATA)

	return buf.Bytes()
}

func uint16ToBytes(val uint16) []byte {
	return []byte{byte(val >> 8), byte(val & 0xFF)}
}

func uint32ToBytes(val uint32) []byte {
	return []byte{byte(val >> 24), byte(val >> 16 & 0xFF), byte(val >> 8 & 0xFF), byte(val & 0xFF)}
}

func (r *Zonefile) getSOAindex() int {
	for i, rr := range r.RRset[r.Zone] {
		if rr.Type == "SOA" {
			return i
		}
	}
	return -1
}
