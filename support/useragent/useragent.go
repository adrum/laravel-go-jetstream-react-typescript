// Package useragent describes the browser and platform behind a User-Agent
// header, for the list of a user's browser sessions.
package useragent

import "regexp"

// Agent is what a User-Agent header says about a device.
type Agent struct {
	IsDesktop bool   `json:"is_desktop"`
	Platform  string `json:"platform"`
	Browser   string `json:"browser"`
}

type rule struct {
	name    string
	pattern *regexp.Regexp
}

func rules(pairs ...string) []rule {
	list := make([]rule, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		list = append(list, rule{pairs[i], regexp.MustCompile("(?i)" + pairs[i+1])})
	}

	return list
}

// The mobile platforms are checked before the desktop ones, so an iPhone
// isn't reported as OS X.
var platforms = rules(
	"AndroidOS", `Android`,
	"BlackBerryOS", `blackberry|\bBB10\b|rim tablet os`,
	"WindowsPhoneOS", `Windows Phone|IEMobile|WPDesktop`,
	"iOS", `\biPhone.*Mobile|\biPod|\biPad|AppleCoreMedia`,
	"iPadOS", `CPU OS 1[3-9]_\d|iPadOS`,
	"webOS", `webOS|hpwOS`,
	"ChromeOS", `CrOS`,
	"Windows", `Windows`,
	"OS X", `Mac OS X`,
	"Debian", `Debian`,
	"Ubuntu", `Ubuntu`,
	"Macintosh", `PPC`,
	"OpenBSD", `OpenBSD`,
	"Linux", `Linux`,
)

var browsers = rules(
	"Opera Mini", `Opera Mini`,
	"Opera", `Opera|OPR`,
	"Edge", `Edge|Edg`,
	"Coc Coc", `coc_coc_browser`,
	"UCBrowser", `UCBrowser`,
	"Vivaldi", `Vivaldi`,
	"Chrome", `Chrome|CriOS`,
	"Firefox", `Firefox|FxiOS`,
	"Safari", `Safari`,
	"IE", `MSIE|IEMobile|MSIEMobile|Trident/[.0-9]+`,
	"Netscape", `Netscape`,
	"Mozilla", `Mozilla`,
	"WeChat", `MicroMessenger`,
)

var (
	mobile  = regexp.MustCompile(`(?i)Mobile|iPhone|iPod|Android.*Mobile|BlackBerry|BB10|Windows Phone|IEMobile|webOS|Opera Mini`)
	tablet  = regexp.MustCompile(`(?i)iPad|Tablet|Kindle|Silk|PlayBook`)
	android = regexp.MustCompile(`(?i)Android`)
)

// Parse describes the device that sent the User-Agent header.
func Parse(header string) Agent {
	return Agent{
		IsDesktop: header != "" && !mobile.MatchString(header) && !isTablet(header),
		Platform:  match(platforms, header),
		Browser:   match(browsers, header),
	}
}

func isTablet(header string) bool {
	return tablet.MatchString(header) || android.MatchString(header) && !mobile.MatchString(header)
}

func match(list []rule, header string) string {
	for _, r := range list {
		if r.pattern.MatchString(header) {
			return r.name
		}
	}

	return ""
}
