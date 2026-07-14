package logger

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

var stdinReader = bufio.NewReader(os.Stdin)

func promptPrefix() string {
	return paint(cCyan, "?") + " "
}

func chevron() string {
	return " " + paint(cGray, "›") + " "
}

func Prompt(question string) string {
	std.mu.Lock()
	fmt.Fprint(std.out, promptPrefix()+paint(cBold, question)+chevron())
	std.mu.Unlock()
	line, _ := stdinReader.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func PromptDefault(question, def string) string {
	std.mu.Lock()
	fmt.Fprint(std.out, promptPrefix()+paint(cBold, question)+" "+paint(cGray, "("+def+")")+chevron())
	std.mu.Unlock()
	line, _ := stdinReader.ReadString('\n')
	v := strings.TrimRight(line, "\r\n")
	if v == "" {
		return def
	}
	return v
}

func PromptSecret(question string) string {
	std.mu.Lock()
	fmt.Fprint(std.out, promptPrefix()+paint(cBold, question)+chevron())
	std.mu.Unlock()
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(std.out)
	if err != nil {
		return ""
	}
	return string(b)
}

func Confirm(question string, def bool) bool {
	hint := "(y/N)"
	if def {
		hint = "(Y/n)"
	}
	std.mu.Lock()
	fmt.Fprint(std.out, promptPrefix()+paint(cBold, question)+" "+paint(cGray, hint)+chevron())
	std.mu.Unlock()
	line, _ := stdinReader.ReadString('\n')
	v := strings.ToLower(strings.TrimSpace(line))
	if v == "" {
		return def
	}
	return v == "y" || v == "yes"
}

func Select(question string, options []string) int {
	for {
		std.mu.Lock()
		fmt.Fprintln(std.out, promptPrefix()+paint(cBold, question))
		for i, opt := range options {
			fmt.Fprintf(std.out, "  %s %s\n", paint(cCyan, strconv.Itoa(i+1)+")"), opt)
		}
		fmt.Fprint(std.out, chevron())
		std.mu.Unlock()
		line, _ := stdinReader.ReadString('\n')
		v := strings.TrimSpace(line)
		n, err := strconv.Atoi(v)
		if err == nil && n >= 1 && n <= len(options) {
			return n - 1
		}
		Warn("invalid choice, try again")
	}
}