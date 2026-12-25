package requests

import (
	"strconv"
	"strings"
)

// Whether an address names a server is read here rather than by net/url, because
// that package brings net/netip into the command line program, and a program that
// promises to connect to nothing is easier to believe with no package for
// networks in it. The test of addresses asks net/url for a second opinion.

const (
	digits  = "0123456789"
	inBytes = digits + "abcdefABCDEF"
	inNames = digits + "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

// reachable reports whether a text is a server with or without a port: a name, an
// address in numbers, or one of IPv6 in square brackets.
func reachable(server string) bool {
	if inside, begun := strings.CutPrefix(server, "["); begun {
		inside, after, closed := strings.Cut(inside, "]")
		port, numbered := strings.CutPrefix(after, ":")
		return closed && strings.Count(inside, ":") >= 2 && madeOf(inside, inBytes+":.") &&
			(after == "" || numbered && portFits(port))
	}
	name, port, numbered := strings.Cut(server, ":")
	return strings.ContainsAny(name, inNames) && madeOf(name, inNames+"-._") && (!numbered || portFits(port))
}

func madeOf(text, allowed string) bool {
	return strings.Trim(text, allowed) == ""
}

func portFits(written string) bool {
	port, err := strconv.Atoi(written)
	return err == nil && madeOf(written, digits) && port > 0 && port <= 65535
}

// halfWritten reports whether an address holds a percent sign that does not stand
// for a byte.
func halfWritten(address string) bool {
	for at := strings.IndexByte(address, '%'); at >= 0; at = strings.IndexByte(address, '%') {
		if len(address) < at+3 || !madeOf(address[at+1:at+3], inBytes) {
			return true
		}
		address = address[at+3:]
	}
	return false
}
