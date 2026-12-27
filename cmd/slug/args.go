package main

import (
	"strconv"
	"strings"
)

// The command line follows the conventions of the Blood reference, which
// match clap: long options take --name VALUE or --name=VALUE, short options
// can be grouped (-ku) and take a value attached (-s_) or as the next
// argument, a value option always takes the next argument even when it starts
// with '-', and "--" ends the options. Help and version act as soon as they
// are read; a bad --max-length number is reported after every argument has
// been read.

const helpText = `Turn a title into a URL slug.

Usage: slug [OPTIONS] [TEXT]...

Arguments:
  [TEXT]...  The title to slugify; several words are joined with spaces

Options:
  -s, --separator <SEP>  Separator between words: - or _ (also hyphen, underscore) [default: -]
  -m, --max-length <N>   Longest slug in characters, cut at a word boundary; 0 for no limit
                         [default: 0]
  -k, --keep-case        Keep upper-case letters
  -u, --unicode          Keep letters of every script as Unicode instead of transliterating to ASCII
      --stdin            Read one title per line from standard input
      --json             Print JSON: one object per input
  -h, --help             Print help
  -V, --version          Print version

Exit status: 0 on success, 1 when the slug is empty (no letters or digits), 2 on bad usage.

Examples:
  slug "Crème Brûlée & Co."
  slug --separator _ "Hello, World!"
  slug --max-length 20 "A very long article title here"
  slug --unicode "Привет мир"
  slug --json "Hello, World!"
`

const version = "0.1.0"

// args holds the parsed command line.
type args struct {
	separator string
	maxLength uint64
	keepCase  bool
	unicode   bool
	stdin     bool
	json      bool
	text      []string
}

// action is what the command line asks for.
type action int

const (
	actionRun action = iota
	actionHelp
	actionVersion
)

// usageError is a command-line error, printed as "error: <msg>" with the
// usage line. arg is set for an unexpected argument, which adds a tip.
type usageError struct {
	msg string
	arg string
}

func (e *usageError) Error() string {
	var b strings.Builder
	b.WriteString("error: " + e.msg + "\n\n")
	if e.arg != "" {
		b.WriteString("  tip: to pass '" + e.arg + "' as a value, use '-- " + e.arg + "'\n\n")
	}
	b.WriteString("Usage: slug [OPTIONS] [TEXT]...\n\nFor more information, try '--help'.\n")
	return b.String()
}

func unexpected(arg string) *usageError {
	return &usageError{msg: "unexpected argument '" + arg + "' found", arg: arg}
}

// option describes one command-line option.
type option struct {
	long, short string
	value       string // value name for options that take one, such as "SEP"
}

var options = []option{
	{long: "separator", short: "s", value: "SEP"},
	{long: "max-length", short: "m", value: "N"},
	{long: "keep-case", short: "k"},
	{long: "unicode", short: "u"},
	{long: "stdin"},
	{long: "json"},
	{long: "help", short: "h"},
	{long: "version", short: "V"},
}

// display is how errors name the option, such as "--max-length <N>".
func (o option) display() string {
	if o.value == "" {
		return "--" + o.long
	}
	return "--" + o.long + " <" + o.value + ">"
}

// parseArgs reads the command line (without the program name).
func parseArgs(argv []string) (args, action, error) {
	a := args{separator: "-"}
	maxLength := ""
	seen := map[string]bool{}

	// set applies option o; it returns an action when o is help or version.
	set := func(o option, val string) (action, error) {
		if o.value != "" {
			if seen[o.long] {
				return actionRun, &usageError{msg: "the argument '" + o.display() + "' cannot be used multiple times"}
			}
			seen[o.long] = true
		}
		switch o.long {
		case "separator":
			a.separator = val
		case "max-length":
			maxLength = val
		case "keep-case":
			a.keepCase = true
		case "unicode":
			a.unicode = true
		case "stdin":
			a.stdin = true
		case "json":
			a.json = true
		case "help":
			return actionHelp, nil
		case "version":
			return actionVersion, nil
		}
		return actionRun, nil
	}
	missing := func(o option) error {
		return &usageError{msg: "a value is required for '" + o.display() + "' but none was supplied"}
	}

	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		switch {
		case arg == "--":
			a.text = append(a.text, argv[i+1:]...)
			i = len(argv)

		case strings.HasPrefix(arg, "--"):
			name, val, hasVal := strings.Cut(arg[2:], "=")
			o, ok := findOption(func(o option) bool { return o.long == name })
			if !ok || name == "" {
				if name == "" {
					return a, actionRun, unexpected(arg)
				}
				return a, actionRun, unexpected("--" + name)
			}
			if o.value == "" && hasVal {
				return a, actionRun, &usageError{msg: "unexpected value '" + val + "' for '" + o.display() + "' found; no more were expected"}
			}
			if o.value != "" && !hasVal {
				if i+1 >= len(argv) {
					return a, actionRun, missing(o)
				}
				i++
				val = argv[i]
			}
			if act, err := set(o, val); err != nil || act != actionRun {
				return a, act, err
			}

		case strings.HasPrefix(arg, "-") && arg != "-":
			cluster := arg[1:]
			for j, r := range cluster {
				o, ok := findOption(func(o option) bool { return o.short == string(r) })
				if !ok {
					return a, actionRun, unexpected("-" + string(r))
				}
				val := ""
				if o.value != "" {
					val = cluster[j+len(string(r)):]
					if val == "" {
						if i+1 >= len(argv) {
							return a, actionRun, missing(o)
						}
						i++
						val = argv[i]
					}
				}
				if act, err := set(o, val); err != nil || act != actionRun {
					return a, act, err
				}
				if o.value != "" {
					break
				}
			}

		default:
			a.text = append(a.text, arg)
		}
	}

	if seen["max-length"] {
		n, err := parseCount(maxLength)
		if err != nil {
			return a, actionRun, &usageError{msg: "invalid value '" + maxLength + "' for '--max-length <N>': " + err.Error()}
		}
		a.maxLength = n
	}
	return a, actionRun, nil
}

func findOption(match func(option) bool) (option, bool) {
	for _, o := range options {
		if match(o) {
			return o, true
		}
	}
	return option{}, false
}

type countError string

func (e countError) Error() string { return string(e) }

// parseCount parses a non-negative decimal number: ASCII digits with an
// optional leading '+'.
func parseCount(s string) (uint64, error) {
	digits := strings.TrimPrefix(s, "+")
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return 0, countError("expected a number")
	}
	n, err := strconv.ParseUint(digits, 10, 64)
	if err != nil {
		return 0, countError("expected a number at most " + strconv.FormatUint(^uint64(0), 10))
	}
	return n, nil
}
