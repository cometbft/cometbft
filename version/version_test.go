package version

import (
	"runtime/debug"
	"testing"
)

func TestModuleVersion(t *testing.T) {
	cases := map[string]struct {
		info *debug.BuildInfo
		want string
	}{
		"cometbft built from a tag": {
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.40.1"}},
			want: "0.40.1",
		},
		"cometbft built without a tag": {
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}},
			want: "",
		},
		"cometbft built from an untagged commit": {
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.0.0-20261203062328-1a839d6982a5+dirty"}},
			want: "",
		},
		"cometbft built after a tag on another release line": {
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v0.38.28-0.20261203062328-1a839d6982a5"}},
			want: "",
		},
		"application importing a fork of cometbft": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/chain"},
				Deps: []*debug.Module{{Path: modulePath, Version: "v0.38.27", Replace: &debug.Module{Path: "github.com/fork/cometbft", Version: "v0.38.27-fork.1"}}},
			},
			want: "0.38.27-fork.1",
		},
		"application replacing cometbft with a local path": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/chain"},
				Deps: []*debug.Module{{Path: modulePath, Version: "v0.38.27", Replace: &debug.Module{Path: "../cometbft"}}},
			},
			want: "0.38.27",
		},
		"application importing cometbft": {
			info: &debug.BuildInfo{
				Main: debug.Module{Path: "example.com/chain", Version: "v1.2.3"},
				Deps: []*debug.Module{{Path: "github.com/other/mod", Version: "v9.9.9"}, {Path: modulePath, Version: "v0.38.27"}},
			},
			want: "0.38.27",
		},
		"application without cometbft": {
			info: &debug.BuildInfo{Main: debug.Module{Path: "example.com/chain", Version: "v1.2.3"}},
			want: "",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := moduleVersion(tc.info); got != tc.want {
				t.Fatalf("moduleVersion() = %q, want %q", got, tc.want)
			}
		})
	}
}
