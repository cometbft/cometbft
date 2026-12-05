package version

import (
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

// moduleVersion returns the CometBFT module version recorded in info, without
// the leading "v", or "" if info records none.
func moduleVersion(info *debug.BuildInfo) string {
	mods := append([]*debug.Module{&info.Main}, info.Deps...)
	for _, m := range mods {
		if m == nil || m.Path != modulePath {
			continue
		}
		// "(devel)" and v0.0.0 pseudo-versions come from untagged builds and
		// say nothing about the release.
		if m.Version == "" || m.Version == "(devel)" || strings.HasPrefix(m.Version, "v0.0.0-") {
			return ""
		}
		return strings.TrimPrefix(m.Version, "v")
	}
	return ""
}
