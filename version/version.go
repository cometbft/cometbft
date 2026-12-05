package version

import (
	"regexp"
	"runtime/debug"
	"strings"
)

const (
	// ABCISemVer is the semantic version of the ABCI protocol
	ABCISemVer  = "2.0.0"
	ABCIVersion = ABCISemVer
	// P2PProtocol versions all p2p behavior and msgs.
	// This includes proposer selection.
	P2PProtocol uint64 = 8

	// BlockProtocol versions all block data structures and processing.
	// This includes validity of blocks and state updates.
	BlockProtocol uint64 = 11

	// fallbackSemVer is reported when the build carries no CometBFT module
	// version, such as `go run` or `go test` inside this repository.
	fallbackSemVer = "0.40.0"

	modulePath = "github.com/cometbft/cometbft"
)

// TMCoreSemVer is the version of CometBFT in this binary, read from the Go
// build info: the tag of a CometBFT build, or the required CometBFT module
// version of an application that imports CometBFT. It falls back to
// fallbackSemVer when the build info carries no version.
var TMCoreSemVer = semVer()

// TMGitCommitHash uses git rev-parse HEAD to find commit hash which is helpful
// for the engineering team when working with the cometbft binary. See Makefile
var TMGitCommitHash = ""

func semVer() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return fallbackSemVer
	}
	if v := moduleVersion(info); v != "" {
		return v
	}
	return fallbackSemVer
}

// pseudoVersion matches the timestamp and commit suffix of a Go
// pseudo-version, such as v0.40.2-0.20261203062328-1a839d6982a5.
var pseudoVersion = regexp.MustCompile(`[-.]\d{14}-[0-9a-f]{12}(\+|$)`)

// moduleVersion returns the CometBFT module version recorded in info, without
// the leading "v", or "" if info records none. A replace directive decides the
// version: a fork reports its own version, a local path reports none.
func moduleVersion(info *debug.BuildInfo) string {
	mods := append([]*debug.Module{&info.Main}, info.Deps...)
	for _, m := range mods {
		if m == nil || m.Path != modulePath {
			continue
		}
		v := m.Version
		if m.Replace != nil {
			// A path replace builds local code that the required version does
			// not describe, so it reports no version.
			v = m.Replace.Version
		}
		// "(devel)" and pseudo-versions come from untagged builds, and their
		// base tag can belong to another release line.
		if v == "" || v == "(devel)" || pseudoVersion.MatchString(v) {
			return ""
		}
		return strings.TrimPrefix(v, "v")
	}
	return ""
}
