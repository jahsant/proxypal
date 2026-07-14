package logger

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	cReset   = "\033[0m"
	cDim     = "\033[2m"
	cBold    = "\033[1m"
	cRed     = "\033[31m"
	cGreen   = "\033[32m"
	cYellow  = "\033[33m"
	cBlue    = "\033[34m"
	cMagenta = "\033[35m"
	cCyan    = "\033[36m"
	cGray    = "\033[90m"
)

var levelNames = [...]string{"DBG", "INF", "WRN", "ERR"}
var levelColors = [...]string{cCyan, cGreen, cYellow, cRed}

type writer struct {
	mu  sync.Mutex
	out io.Writer
	err io.Writer
	in  io.Reader
}

var std = &writer{
	out: os.Stdout,
	err: os.Stderr,
	in:  os.Stdin,
}

func paint(color, s string) string {
	if !colorEnabled() {
		return s
	}
	return color + s + cReset
}

func log(level Level, msg string, args ...any) {
	if !levelEnabled(level) {
		return
	}
	std.mu.Lock()
	defer std.mu.Unlock()

	ts := time.Now().Format("15:04:05.000")
	lvl := levelNames[level]
	lvlColor := levelColors[level]

	var sep string
	if colorEnabled() {
		sep = paint(cGray, "│")
	} else {
		sep = "|"
	}

	target := std.out
	if level >= ERROR {
		target = std.err
	}

	if isProd() {
		fmt.Fprintf(target, "%s %s %s", ts, paint(lvlColor, lvl), paint(cBold, msg))
		writeKV(target, args)
		fmt.Fprintln(target)
		return
	}

	caller := getCaller()
	fmt.Fprintf(target, "%s %s %s %s %s %s %s",
		paint(cGray, ts), sep,
		paint(lvlColor, lvl), sep,
		paint(cGray, padRight(caller, 24)), sep,
		paint(cBold, msg))
	writeKV(target, args)
	fmt.Fprintln(target)
}

func writeKV(w io.Writer, args []any) {
	i := 0
	for ; i < len(args)-1; i += 2 {
		k := fmt.Sprint(args[i])
		v := fmt.Sprint(args[i+1])
		fmt.Fprintf(w, " %s=%s", paint(cCyan, k), paint(cMagenta, v))
	}
	if i < len(args) {
		fmt.Fprintf(w, " %s=%s", paint(cRed, "!BADKEY"), paint(cMagenta, fmt.Sprint(args[i])))
	}
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}

func getCaller() string {
	for skip := 2; skip < 12; skip++ {
		_, file, line, ok := runtime.Caller(skip)
		if !ok {
			return "?"
		}
		if strings.Contains(file, "/modules/logger/") {
			continue
		}
		parts := strings.Split(file, "/")
		if len(parts) >= 2 {
			return fmt.Sprintf("%s/%s:%d", parts[len(parts)-2], parts[len(parts)-1], line)
		}
		return fmt.Sprintf("%s:%d", parts[len(parts)-1], line)
	}
	return "?"
}