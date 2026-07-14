package logger

import (
	"fmt"
	"strings"

	"proxypal/modules/conf"
)

var asciiArt = []string{
	`██████╗ ██████╗  ██████╗ ██╗  ██╗██╗   ██╗██████╗  █████╗ ██╗     `,
	`██╔══██╗██╔══██╗██╔═══██╗╚██╗██╔╝╚██╗ ██╔╝██╔══██╗██╔══██╗██║     `,
	`██████╔╝██████╔╝██║   ██║ ╚███╔╝  ╚████╔╝ ██████╔╝███████║██║     `,
	`██╔═══╝ ██╔══██╗██║   ██║ ██╔██╗   ╚██╔╝  ██╔═══╝ ██╔══██║██║     `,
	`██║     ██║  ██║╚██████╔╝██╔╝ ██╗   ██║   ██║     ██║  ██║███████╗`,
	`╚═╝     ╚═╝  ╚═╝ ╚═════╝ ╚═╝  ╚═╝   ╚═╝   ╚═╝     ╚═╝  ╚═╝╚══════╝`,
}

var gradient = []string{cCyan, cCyan, cBlue, cMagenta, cMagenta, cMagenta}

func ASCIIArt() {
	std.mu.Lock()
	defer std.mu.Unlock()
	for i, line := range asciiArt {
		if colorEnabled() {
			fmt.Fprintln(std.out, gradient[i]+line+cReset)
		} else {
			fmt.Fprintln(std.out, line)
		}
	}
	tag := conf.Tagline + " · v" + conf.Version
	pad := strings.Repeat(" ", max(0, (len(asciiArt[0])-len(tag))/2))
	if colorEnabled() {
		fmt.Fprintln(std.out, pad+paint(cGray, tag))
	} else {
		fmt.Fprintln(std.out, pad+tag)
	}
	fmt.Fprintln(std.out)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}