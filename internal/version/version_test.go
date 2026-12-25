package version

import "testing"

// A build from a checkout one commit past v0.2.1 is stamped
// "v0.2.2-0.20261211130604-cc7922178f97" (observed 2026-12-25 with go1.26.12);
// it used to be announced as the MCP serverInfo.version.
func TestResolveIgnoresPseudoVersions(t *testing.T) {
	cases := map[string]string{
		"":                                     Version,
		"(devel)":                              Version,
		"v0.0.0-20260911203120-40de1128abcd":   Version,
		"v0.2.2-0.20261211130604-cc7922178f97": Version,
		"v0.3.0-rc.1.0.20261211130604-cc7922178f97": Version,
		"v0.2.1+dirty": Version,
		"v0.2.1-0.20261211130604-cc7922178f97+dirty": Version,
		"v0.2.1":      "0.2.1",
		"v0.3.0-rc.1": "0.3.0-rc.1",
	}
	for in, want := range cases {
		if got := resolve(in); got != want {
			t.Errorf("resolve(%q) = %q, want %q", in, got, want)
		}
	}
}
