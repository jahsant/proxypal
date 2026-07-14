package logger

import (
	"os"
	"sync/atomic"

	"golang.org/x/term"

	"proxypal/modules/conf"
)

type Level int32

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
)

var (
	minLevel atomic.Int32
	colorOn  atomic.Bool
)

func init() {
	SetMode(conf.Mode)
	if _, noColor := os.LookupEnv("NO_COLOR"); noColor {
		colorOn.Store(false)
		return
	}
	colorOn.Store(term.IsTerminal(int(os.Stdout.Fd())))
}

func SetMode(mode string) {
	switch mode {
	case "debug":
		minLevel.Store(int32(DEBUG))
	default:
		minLevel.Store(int32(INFO))
	}
	conf.Mode = mode
}

func SetLevel(l Level) { minLevel.Store(int32(l)) }
func SetColor(on bool) { colorOn.Store(on) }

func levelEnabled(l Level) bool { return int32(l) >= minLevel.Load() }
func colorEnabled() bool        { return colorOn.Load() }
func isProd() bool              { return minLevel.Load() > int32(DEBUG) }