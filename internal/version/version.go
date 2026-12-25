// Package version holds the single source of truth for the release version.
//
// server.json, the npm wrapper and the describe manifest all read this value;
// a test asserts they agree so a release cannot ship with drifting numbers.
package version

import (
	"regexp"
	"runtime/debug"
)

// Version is bumped by hand on release. `go install ...@vX.Y.Z` builds report
// the module version instead when it is available (see Get).
const Version = "0.2.1"

// Name is the manifest/tool name used across the arsenal.
const Name = "mef"

// Get returns the module version stamped by `go install pkg@vX.Y.Z`, falling
// back to the constant otherwise.
//
// Go also stamps pseudo-versions: "v0.0.0-20260911203120-40de1128" with no
// tag, but "v0.2.2-0.20261211130604-cc7922178f97" for a commit after v0.2.1
// (go build from a checkout, or go install @main). Neither names a release:
// the second claims a 0.2.2 that does not exist. Only a plain release tag is
// trusted; everything else reports the constant, which is what server.json
// and the npm wrapper agree with.
func Get() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		return resolve(info.Main.Version)
	}
	return Version
}

// reRelease matches a release tag: vMAJOR.MINOR.PATCH with an optional
// prerelease that is not a pseudo-version timestamp.
var reRelease = regexp.MustCompile(`^v(\d+\.\d+\.\d+(?:-[0-9A-Za-z.]+)?)$`)

// rePseudo matches the timestamp-and-revision suffix of every pseudo-version
// form (vX.0.0-T-R, vX.Y.Z-pre.0.T-R, vX.Y.Z-0.T-R).
var rePseudo = regexp.MustCompile(`\d{14}-[0-9a-f]{12}$`)

func resolve(stamped string) string {
	m := reRelease.FindStringSubmatch(stamped)
	if m == nil || rePseudo.MatchString(stamped) {
		return Version
	}
	return m[1]
}
