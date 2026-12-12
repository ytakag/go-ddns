# go-ddns

## Requirements

- Go 1.23

## 対応レコードタイプ

- A
- NS
- SOA
- TXT

## Setup (Ubuntu)

```bash
# Install Golang (https://go.dev/wiki/Ubuntu)
sudo add-apt-repository ppa:longsleep/golang-backports
sudo apt update
sudo apt install golang-go -y

# Install go-ddns
sudo make all
# /etc/go-kawakami-dns/config.yamlを編集
# /etc/go-kawakami-dns/zone.yamlを編集
sudo systemctl enable --now go-kawakami-dns.service
```

## config file

```yaml
listenIP: 127.0.0.1
listenPort: 15353
zoneFilePath: ./zone.yaml
ddns:
  parentZone: <127.0.0.1:15353 or ns1.example.com:53>
  zone-ns1.example.com: Pre-Shared-Key-1
  zone-ns2.example.com: Pre-Shared-Key-2
```

## example zone file

```yaml
zone: example.com
rrset:
  "":
    - type: SOA
      ttl: 3600
      value:
        - ns1.example.com
        - admin.example.com
        - 2024101801 # serial
        - 600 # Refresh (10 minutes)
        - 3600 # Retry (1 hour)
        - 604800 # Expire (1 week)
        - 600 # Negative cache TTL (10 minutes)
    - type: NS
      ttl: 3600
      value:
        - ns1.example.com
        - ns2.example.com
    - type: A
      ttl: 300
      value:
        - 192.0.2.10
        - 203.0.113.20
        - 203.0.113.30
  ns1:
    - type: A
      ttl: 3600
      value:
        - 198.51.100.53
  ns2:
    - type: A
      ttl: 3600
      value:
        - 198.51.100.54
  www:
    - type: A
      ttl: 3600
      value:
        - 198.51.100.30
        - 198.51.100.31
  a.sub:
    - type: A
      ttl: 3600
      value:
        - 198.51.100.100
  txt:
    - type: TXT
      ttl: 3600
      value:
        - "Hello, world!"
  zone:
    - type: NS
      ttl: 3600
      value:
        - zone-ns1.example.com
        - zone-ns2.example.com
  zone-ns1:
    - type: A
      ttl: 3600
      value:
        - 203.0.113.40
  zone-ns2:
    - type: A
      ttl: 3600
      value:
        - 203.0.113.42
  hello.example.:
    - type: NS
      ttl: 3600
      value:
        - hello-ns1.example
  hello-ns1.example.:
    - type: A
      ttl: 3600
      value:
        - 203.0.113.222
```

## DDNS

### 親ゾーンのレコードを更新

1. 子ゾーンのサーバから親ゾーンのサーバに対して、トークンを含めた UDP パケットを送信する

```bash
TOKEN=$(echo -n "key" | sha256sum | cut -d' ' -f1)

echo -n $TOKEN | nc -u <ip-address> <listen-port>
echo -n $TOKEN > /dev/udp/<ip-address>/<listen-port>
```

2. 親ゾーンのサーバはトークンを確認し、子ゾーンの NAT 後の IP アドレスをレコードに反映させる

### 子ゾーンのレコードを更新

1. １分毎 (main.yaml `localUpdateInterval`) に子ゾーンのサーバから親ゾーンのサーバに対して、自身の A レコードを問い合わせて、自身のゾーン頂点の A レコードを更新する

#### 制約

- 子ゾーンの SOA の MNAME は、親ゾーンで管理されている必要がある
  - 子ゾーンの SOA の MNAME を親ゾーンのサーバに問い合わせる動作であるため
