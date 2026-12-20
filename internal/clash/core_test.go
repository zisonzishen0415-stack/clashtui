package clash

import (
	"strings"
	"testing"
)

const validConfigWithTUN = `mixed-port: 7890
allow-lan: true
mode: rule
log-level: info
external-controller: 127.0.0.1:9090

dns:
  enable: false

tun:
  enable: true
  stack: system
  auto-route: true
  auto-detect-interface: true
  dns-hijack:
    - any:53

proxies:
  - name: "node1"
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: pwd

proxy-groups:
  - name: Auto
    type: url-test
    proxies:
      - "node1"
    url: http://www.gstatic.com/generate_204
    interval: 300

rules:
  - MATCH,Auto
`

const validConfigNoTUN = `mixed-port: 7890
allow-lan: true
mode: rule
log-level: info
external-controller: 127.0.0.1:9090

dns:
  enable: false

proxies:
  - name: "node1"
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: pwd

proxy-groups:
  - name: Auto
    type: url-test
    proxies:
      - "node1"
    url: http://www.gstatic.com/generate_204
    interval: 300

rules:
  - MATCH,Auto
`

func countOccurrences(s, sub string) int {
	return strings.Count(s, sub)
}

func TestProcessConfigForTUN_AddTUN(t *testing.T) {
	out := string(ProcessConfigForTUN([]byte(validConfigNoTUN), true))

	if got := countOccurrences(out, "\ntun:\n"); got != 1 {
		t.Fatalf("expected exactly one tun block, got %d\n%s", got, out)
	}
	if !strings.Contains(out, "proxies:") {
		t.Fatalf("proxies section lost:\n%s", out)
	}
	if !strings.Contains(out, "proxy-groups:") {
		t.Fatalf("proxy-groups section lost:\n%s", out)
	}
	if !strings.Contains(out, "rules:") {
		t.Fatalf("rules section lost:\n%s", out)
	}
}

func TestProcessConfigForTUN_RemoveTUN(t *testing.T) {
	out := string(ProcessConfigForTUN([]byte(validConfigWithTUN), false))

	if strings.Contains(out, "tun:") {
		t.Fatalf("tun block should be removed:\n%s", out)
	}
	if !strings.Contains(out, "proxy-groups:") {
		t.Fatalf("proxy-groups section lost:\n%s", out)
	}
	if !strings.Contains(out, "proxies:") {
		t.Fatalf("proxies section lost:\n%s", out)
	}
}

func TestProcessConfigForTUN_IdempotentAdd(t *testing.T) {
	once := string(ProcessConfigForTUN([]byte(validConfigWithTUN), true))
	twice := string(ProcessConfigForTUN([]byte(once), true))

	if got := countOccurrences(twice, "\ntun:\n"); got != 1 {
		t.Fatalf("TUN add must be idempotent, got %d tun blocks:\n%s", got, twice)
	}
	if !strings.Contains(twice, "proxy-groups:") {
		t.Fatalf("proxy-groups section lost:\n%s", twice)
	}
}

func TestProcessConfigForTUN_RoundTrip(t *testing.T) {
	removed := string(ProcessConfigForTUN([]byte(validConfigWithTUN), false))
	added := string(ProcessConfigForTUN([]byte(removed), true))

	if got := countOccurrences(added, "\ntun:\n"); got != 1 {
		t.Fatalf("round-trip should yield one tun block, got %d:\n%s", got, added)
	}
	if !strings.Contains(added, "proxy-groups:") {
		t.Fatalf("proxy-groups section lost after round-trip:\n%s", added)
	}
	if !strings.Contains(added, "proxies:") {
		t.Fatalf("proxies section lost after round-trip:\n%s", added)
	}
}

func TestProcessConfigForTUN_PreservesAllSections(t *testing.T) {
	for _, enable := range []bool{true, false} {
		out := string(ProcessConfigForTUN([]byte(validConfigWithTUN), enable))
		for _, section := range []string{"proxies:", "proxy-groups:", "rules:"} {
			if !strings.Contains(out, section) {
				t.Fatalf("enable=%v: %s section lost:\n%s", enable, section, out)
			}
		}
	}
}

func TestBuildConfigFromSubscription_FullConfigPortPrefix(t *testing.T) {
	content := `port: 7890
socks-port: 7891
allow-lan: false
mode: Rule
log-level: info
external-controller: 127.0.0.1:9090
unified-delay: true
hosts:
  time.facebook.com: 17.253.84.125
proxies:
  - name: "node1"
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: pwd
proxy-groups:
  - name: Auto
    type: select
    proxies:
      - "node1"
rules:
  - MATCH,Auto
`

	out, err := buildConfigFromSubscription([]byte(content), 7890, 9090, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	for _, section := range []string{"proxies:", "proxy-groups:", "rules:"} {
		if !strings.Contains(s, section) {
			t.Fatalf("%s section missing:\n%s", section, s)
		}
	}
	dnsCount := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) == "dns:" {
			dnsCount++
		}
	}
	if dnsCount != 1 {
		t.Fatalf("expected exactly one dns section, got %d:\n%s", dnsCount, s)
	}
}

func TestBuildConfigFromSubscription_FullConfigTUNEnabled(t *testing.T) {
	content := `port: 7890
mode: Rule
dns:
  enable: true
proxies:
  - name: "node1"
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: pwd
proxy-groups:
  - name: Auto
    type: select
    proxies:
      - "node1"
rules:
  - MATCH,Auto
`

	out, err := buildConfigFromSubscription([]byte(content), 7890, 9090, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if got := countOccurrences(s, "\ntun:\n"); got != 1 {
		t.Fatalf("expected exactly one tun block, got %d:\n%s", got, s)
	}
	if !strings.Contains(s, "enable: true") {
		t.Fatalf("tun not enabled:\n%s", s)
	}
	for _, section := range []string{"proxies:", "proxy-groups:", "rules:"} {
		if !strings.Contains(s, section) {
			t.Fatalf("%s section missing:\n%s", section, s)
		}
	}
}

func TestBuildConfigFromSubscription_FullConfigTUNDisabled(t *testing.T) {
	content := `port: 7890
mode: Rule
tun:
  enable: true
  stack: system
proxies:
  - name: "node1"
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: pwd
proxy-groups:
  - name: Auto
    type: select
    proxies:
      - "node1"
rules:
  - MATCH,Auto
`

	out, err := buildConfigFromSubscription([]byte(content), 7890, 9090, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if strings.Contains(s, "tun:") {
		t.Fatalf("tun block should be removed:\n%s", s)
	}
	for _, section := range []string{"proxies:", "proxy-groups:", "rules:"} {
		if !strings.Contains(s, section) {
			t.Fatalf("%s section missing:\n%s", section, s)
		}
	}
}

func TestBuildConfigFromSubscription_NodeLinks(t *testing.T) {
	nodes := "ss://YWVzLTEyOC1nY206cHdk@1.2.3.4:443#node1"
	out, err := buildConfigFromSubscription([]byte(nodes), 7890, 9090, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	for _, section := range []string{"proxies:", "proxy-groups:", "rules:"} {
		if !strings.Contains(s, section) {
			t.Fatalf("%s section missing:\n%s", section, s)
		}
	}
	if !strings.Contains(s, "node1") {
		t.Fatalf("node name missing:\n%s", s)
	}
}

func TestBuildConfigFromSubscription_NoValidNodes(t *testing.T) {
	if _, err := buildConfigFromSubscription([]byte("garbage not a link"), 7890, 9090, false); err == nil {
		t.Fatalf("expected error for content with no valid nodes")
	}
}
