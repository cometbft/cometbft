package rpctest

import "strings"

func sanitizePathname(p string) string {
	return strings.NewReplacer("/", "_", `\`, "_", ":", "_").Replace(p)
}
