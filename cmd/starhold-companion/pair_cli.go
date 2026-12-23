package main

import (
	"fmt"
	"os"
	"strings"
)

// resolvePairArgs interprets the arguments after "pair". Two forms exist
// in the wild and both must work:
//
//	starhold-companion pair CODE --server https://server
//	starhold-companion pair https://server CODE
//
// The second is what the README and both installers print, so a URL in
// the code slot means the arguments are server-first. envServer (from
// STARHOLD_SERVER) is the default when no server is named either way.
func resolvePairArgs(args []string, envServer string) (code, server string) {
	server = envServer
	if len(args) == 0 {
		return "", server
	}
	code = strings.TrimSpace(args[0])
	rest := args[1:]
	if len(rest) > 0 && (strings.HasPrefix(code, "http://") || strings.HasPrefix(code, "https://")) &&
		!strings.HasPrefix(rest[0], "-") {
		server, code = code, strings.TrimSpace(rest[0])
		rest = rest[1:]
	}
	for i := 0; i+1 < len(rest); i++ {
		if rest[i] == "--server" {
			server = rest[i+1]
		}
	}
	return code, server
}

// runPairCLI handles the terminal fallback:
//
//	starhold-companion pair CODE --server https://server
//
// It returns true when the CLI path was selected (including failure), so main
// does not fall through to native-messaging stdin handling.
func runPairCLI() bool {
	if len(os.Args) <= 1 || os.Args[1] != "pair" {
		return false
	}
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: starhold-companion pair CODE --server https://your-server")
		os.Exit(2)
	}
	code, server := resolvePairArgs(os.Args[2:], os.Getenv("STARHOLD_SERVER"))
	r := pair(request{Type: "pair", Code: code, Server: server})
	if !r.OK {
		fmt.Fprintln(os.Stderr, "pairing failed:", r.Error)
		fmt.Fprintln(os.Stderr, "usage: starhold-companion pair CODE --server https://your-server")
		os.Exit(1)
	}
	fmt.Printf("paired device %s with %s\n", r.Device, r.Server)
	return true
}
