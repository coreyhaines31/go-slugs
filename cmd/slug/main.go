// Command slug prints the URL slug of a title.
//
//	slug "Crème Brûlée & Co."   # creme-brulee-co
//
// Run slug --help for the options. Exit status: 0 when every input made a
// slug, 1 when a slug is empty or output failed, 2 for bad usage.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/coreyhaines31/go-slugs/slugs"
)

const (
	// exitOK is the status when every input made a slug.
	exitOK = 0
	// exitEmpty is the status when an input has no letters or digits, so its
	// slug is empty, or when writing the output fails.
	exitEmpty = 1
	// exitUsage is the status for bad usage: an unknown flag, a bad value or
	// missing text.
	exitUsage = 2
)

func main() {
	argv := make([]string, len(os.Args)-1)
	for i, arg := range os.Args[1:] {
		argv[i] = toValidUTF8(arg)
	}
	os.Exit(run(argv, os.Stdin, os.Stdout, os.Stderr))
}

// separatorOf returns the separator named by text.
func separatorOf(text string) (slugs.Separator, bool) {
	switch text {
	case "-", "hyphen":
		return slugs.Hyphen, true
	case "_", "underscore":
		return slugs.Underscore, true
	}
	return 0, false
}

// run runs the command on argv (without the program name) and returns its
// exit status.
func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	a, act, err := parseArgs(argv)
	if err != nil {
		fmt.Fprint(stderr, err)
		return exitUsage
	}
	switch act {
	case actionHelp:
		io.WriteString(stdout, helpText)
		return exitOK
	case actionVersion:
		io.WriteString(stdout, version+"\n")
		return exitOK
	}

	sep, ok := separatorOf(a.separator)
	if !ok {
		fmt.Fprintf(stderr, "slug: --separator must be - or _, not '%s'\n", a.separator)
		return exitUsage
	}
	opts := slugs.Options{Separator: sep, MaxLength: a.maxLength, KeepCase: a.keepCase, Unicode: a.unicode}
	e := emitter{options: opts, json: a.json, stdout: stdout, stderr: stderr}

	if a.stdin {
		if len(a.text) > 0 {
			fmt.Fprintln(stderr, "slug: give TEXT or --stdin, not both")
			return exitUsage
		}
		input, err := io.ReadAll(stdin)
		if err != nil {
			return exitEmpty
		}
		if !utf8.Valid(input) {
			fmt.Fprintln(stderr, "slug: standard input is not UTF-8")
			return exitUsage
		}
		status := exitOK
		for _, line := range strings.Split(string(input), "\n") {
			title := strings.TrimRight(line, " \t\n\f\r")
			if title == "" {
				continue
			}
			code, err := e.emit(title)
			if err != nil {
				return exitEmpty
			}
			if code != exitOK {
				status = exitEmpty
			}
		}
		return status
	}

	if len(a.text) == 0 {
		fmt.Fprintln(stderr, "slug: missing TEXT (try 'slug --help')")
		return exitUsage
	}
	code, err := e.emit(strings.Join(a.text, " "))
	if err != nil {
		return exitEmpty
	}
	return code
}

// emitter prints slugs.
type emitter struct {
	options slugs.Options
	json    bool
	stdout  io.Writer
	stderr  io.Writer
}

// emit prints the slug of title and returns its exit status. The error is
// set when writing to standard output fails.
func (e emitter) emit(title string) (int, error) {
	slug := slugs.SlugifyWith(title, e.options)
	var err error
	switch {
	case e.json:
		var b strings.Builder
		b.WriteString(`{"input":`)
		writeJSONString(&b, title)
		b.WriteString(`,"slug":`)
		writeJSONString(&b, slug)
		if slug == "" {
			b.WriteString(`,"error":"no letters or digits"`)
		}
		b.WriteString("}\n")
		_, err = io.WriteString(e.stdout, b.String())
	case slug == "":
		fmt.Fprintf(e.stderr, "slug: no letters or digits in '%s'\n", title)
	default:
		_, err = io.WriteString(e.stdout, slug+"\n")
	}
	if err != nil {
		return exitEmpty, err
	}
	if slug == "" {
		return exitEmpty, nil
	}
	return exitOK, nil
}

// writeJSONString writes s, which is valid UTF-8, as a JSON string. Like the
// Blood reference it escapes only quotes, backslashes and control characters
// below U+0020; encoding/json would also escape <, >, & and U+2028.
func writeJSONString(b *strings.Builder, s string) {
	const hex = "0123456789abcdef"
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 0x20 {
				b.WriteString(`\u00`)
				b.WriteByte(hex[c>>4])
				b.WriteByte(hex[c&0xF])
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
}

// toValidUTF8 replaces each invalid sequence in s with U+FFFD, one per
// maximal ill-formed subpart (the Unicode and Blood rule), so "\xe2\x82"
// becomes one U+FFFD and "\xff\xfe" two.
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r != utf8.RuneError || size > 1 {
			b.WriteString(s[i : i+size])
			i += size
			continue
		}
		b.WriteRune(utf8.RuneError)
		i += illFormedLen(s[i:])
	}
	return b.String()
}

// illFormedLen returns the length of the maximal ill-formed subpart at the
// start of s, which does not begin with a valid UTF-8 sequence: the lead byte
// plus the continuation bytes that could still start a valid sequence.
func illFormedLen(s string) int {
	lo, hi, need := byte(0x80), byte(0xBF), 0
	switch b := s[0]; {
	case b >= 0xC2 && b <= 0xDF:
		need = 1
	case b == 0xE0:
		lo, need = 0xA0, 2
	case b == 0xED:
		hi, need = 0x9F, 2
	case b >= 0xE1 && b <= 0xEF:
		need = 2
	case b == 0xF0:
		lo, need = 0x90, 3
	case b == 0xF4:
		hi, need = 0x8F, 3
	case b >= 0xF1 && b <= 0xF3:
		need = 3
	}
	n := 1
	for n <= need && n < len(s) && s[n] >= lo && s[n] <= hi {
		lo, hi = 0x80, 0xBF
		n++
	}
	return n
}
