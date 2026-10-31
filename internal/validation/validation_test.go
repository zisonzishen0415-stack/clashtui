package validation

import "testing"

func TestIsFullConfig(t *testing.T) {
	fullPortPrefix := `port: 7890
socks-port: 7891
allow-lan: false
mode: Rule
proxies:
  - name: n1
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: p
proxy-groups:
  - name: Auto
    type: select
    proxies: [n1]
rules:
  - MATCH,Auto
`

	fullMixedPort := `mixed-port: 7890
proxies:
  - name: n1
    type: ss
    server: 1.2.3.4
    port: 443
    cipher: aes-128-gcm
    password: p
proxy-groups:
  - name: Auto
    type: select
    proxies: [n1]
rules:
  - MATCH,Auto
`

	cases := []struct {
		name    string
		content string
		want    bool
	}{
		{"full config starting with port", fullPortPrefix, true},
		{"full config starting with mixed-port", fullMixedPort, true},
		{"node links", "vmess://abc\nvless://def", false},
		{"base64 node links", "dm1lc3M6Ly9hYmM=", false},
		{"empty", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsFullConfig([]byte(tc.content)); got != tc.want {
				t.Fatalf("IsFullConfig() = %v, want %v", got, tc.want)
			}
		})
	}
}
