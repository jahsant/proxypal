package logger

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"
)

const (
	cReset  = "\033[0m"
	cBold   = "\033[1m"
	cRed    = "\033[31m"
	cGreen  = "\033[32m"
	cYellow = "\033[33m"
	cCyan   = "\033[36m"
	cGray   = "\033[90m"
	cMag    = "\033[35m"
)

type writer struct {
	mu  sync.Mutex
	out io.Writer
	err io.Writer
}

var (
	std = &writer{out: os.Stdout, err: os.Stderr}

	colorOn = func() bool {
		if _, ok := os.LookupEnv("NO_COLOR"); ok {
			return false
		}
		return term.IsTerminal(int(os.Stdout.Fd()))
	}()
)

func paint(color, s string) string {
	if !colorOn {
		return s
	}
	return color + s + cReset
}

func log(levelColor, level string, target io.Writer, msg string, args []any) {
	std.mu.Lock()
	defer std.mu.Unlock()
	ts := time.Now().Format("15:04:05.000")
	sep := "|"
	if colorOn {
		sep = paint(cGray, "│")
	}
	fmt.Fprintf(target, "%s %s %s %s %s",
		paint(cGray, ts), sep,
		paint(levelColor, level), sep,
		paint(cBold, msg),
	)
	writeKV(target, args)
	fmt.Fprintln(target)
}

func writeKV(w io.Writer, args []any) {
	i := 0
	for ; i < len(args)-1; i += 2 {
		fmt.Fprintf(w, " %s=%s",
			paint(cCyan, fmt.Sprint(args[i])),
			paint(cMag, fmt.Sprint(args[i+1])),
		)
	}
	if i < len(args) {
		fmt.Fprintf(w, " %s=%s", paint(cRed, "!BADKEY"), paint(cMag, fmt.Sprint(args[i])))
	}
}

func Info(msg string, args ...any)  { log(cGreen, "INF", std.out, msg, args) }
func Warn(msg string, args ...any)  { log(cYellow, "WRN", std.out, msg, args) }
func Error(msg string, args ...any) { log(cRed, "ERR", std.err, msg, args) }

func Fatal(msg string, args ...any) {
	Error(msg, args...)
	os.Exit(1)
}

func Banner(name, version string) {
	std.mu.Lock()
	defer std.mu.Unlock()
	line := fmt.Sprintf("━━━ %s v%s ━━━", name, version)
	if colorOn {
		fmt.Fprintln(std.out, paint(cCyan, line))
	} else {
		fmt.Fprintln(std.out, line)
	}
}

func Prompt(question string) string {
	std.mu.Lock()
	prefix := paint(cCyan, "?") + " "
	chev := " " + paint(cGray, "›") + " "
	fmt.Fprint(std.out, prefix+paint(cBold, question)+chev)
	std.mu.Unlock()
	r := bufio.NewReader(os.Stdin)
	line, err := r.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\r\n")
}

func PromptSecret(question string) string {
	std.mu.Lock()
	prefix := paint(cCyan, "?") + " "
	chev := " " + paint(cGray, "›") + " "
	fmt.Fprint(std.out, prefix+paint(cBold, question)+chev)
	std.mu.Unlock()
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(std.out)
	if err != nil {
		return ""
	}
	return strings.TrimRight(string(b), "\r\n")
}