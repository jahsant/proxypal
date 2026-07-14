package logger

import (
	"fmt"
	"os"
)

func Debug(msg string, args ...any) { log(DEBUG, msg, args...) }
func Info(msg string, args ...any)  { log(INFO, msg, args...) }
func Warn(msg string, args ...any)  { log(WARN, msg, args...) }
func Error(msg string, args ...any) { log(ERROR, msg, args...) }

func Panic(msg string, args ...any) {
	log(ERROR, msg, args...)
	panic(msg)
}

func Fatal(msg string, args ...any) {
	log(ERROR, msg, args...)
	os.Exit(1)
}

func Banner(name, version string) {
	std.mu.Lock()
	defer std.mu.Unlock()
	line := fmt.Sprintf("━━━ %s v%s ━━━", name, version)
	if colorEnabled() {
		fmt.Fprintln(std.out, paint(cCyan, line))
	} else {
		fmt.Fprintln(std.out, line)
	}
}