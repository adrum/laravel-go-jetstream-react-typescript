package useragent

import "testing"

func TestParse(t *testing.T) {
	cases := map[string]Agent{
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36": {
			IsDesktop: true, Platform: "OS X", Browser: "Chrome",
		},
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1": {
			IsDesktop: false, Platform: "iOS", Browser: "Safari",
		},
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0": {
			IsDesktop: true, Platform: "Windows", Browser: "Edge",
		},
		"Mozilla/5.0 (X11; Ubuntu; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0": {
			IsDesktop: true, Platform: "Ubuntu", Browser: "Firefox",
		},
	}

	for header, want := range cases {
		if got := Parse(header); got != want {
			t.Errorf("Parse(%q) = %+v, want %+v", header, got, want)
		}
	}
}
