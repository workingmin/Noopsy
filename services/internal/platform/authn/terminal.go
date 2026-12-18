// Package authn issues and verifies terminal-scoped session tokens.
package authn

import "strings"

// Terminal describes one of the seven client terminals.
type Terminal struct {
	Code   string
	Name   string
	Cookie string
	Prefix string
}

var registry = []Terminal{
	{Code: "s1", Name: "S1 学生端", Cookie: "tap_s1_session", Prefix: "/api/v1/student"},
	{Code: "s2", Name: "S2 家长端", Cookie: "tap_s2_session", Prefix: "/api/v1/parent"},
	{Code: "s3", Name: "S3 教职工端", Cookie: "tap_s3_session", Prefix: "/api/v1/staff"},
	{Code: "s4a", Name: "S4a 校级管理端", Cookie: "tap_s4a_session", Prefix: "/api/v1/school"},
	{Code: "s4b", Name: "S4b 区级管理端", Cookie: "tap_s4b_session", Prefix: "/api/v1/district"},
	{Code: "s5", Name: "S5 咨询服务端", Cookie: "tap_s5_session", Prefix: "/api/v1/counselor"},
	{Code: "s6", Name: "S6 运营后台", Cookie: "tap_s6_session", Prefix: "/api/v1/ops"},
}

// Terminals returns a copy of the terminal registry.
func Terminals() []Terminal {
	out := make([]Terminal, len(registry))
	copy(out, registry)
	return out
}

// TerminalByCode resolves a terminal by its audience code.
func TerminalByCode(code string) (Terminal, bool) {
	for _, t := range registry {
		if t.Code == code {
			return t, true
		}
	}
	return Terminal{}, false
}

// TerminalForPath resolves the terminal whose API prefix owns the path.
func TerminalForPath(path string) (Terminal, bool) {
	var best Terminal
	found := false
	for _, t := range registry {
		if path == t.Prefix || strings.HasPrefix(path, t.Prefix+"/") {
			if !found || len(t.Prefix) > len(best.Prefix) {
				best = t
				found = true
			}
		}
	}
	return best, found
}

// CookieName returns the session cookie name of a terminal.
func CookieName(code string) string {
	if t, ok := TerminalByCode(code); ok {
		return t.Cookie
	}
	return ""
}
