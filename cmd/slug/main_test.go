package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// result is one run of the command.
type result struct {
	code           int
	stdout, stderr string
}

func runWith(stdin string, argv ...string) result {
	var out, errOut bytes.Buffer
	code := run(argv, strings.NewReader(stdin), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func slug(argv ...string) result { return runWith("", argv...) }

func expect(t *testing.T, got result, code int, stdout string) {
	t.Helper()
	if got.code != code || got.stdout != stdout {
		t.Errorf("got exit %d stdout %q (stderr %q), want exit %d stdout %q", got.code, got.stdout, got.stderr, code, stdout)
	}
}

func TestPrintsTheSlug(t *testing.T) {
	expect(t, slug("Crème Brûlée & Co."), exitOK, "creme-brulee-co\n")
}

func TestJoinsSeveralWords(t *testing.T) {
	expect(t, slug("Hello,", "World!"), exitOK, "hello-world\n")
}

func TestSeparatorOption(t *testing.T) {
	expect(t, slug("--separator", "_", "Hello, World!"), exitOK, "hello_world\n")
	expect(t, slug("-s", "-", "Hello, World!"), exitOK, "hello-world\n")
	expect(t, slug("--separator", "underscore", "a b"), exitOK, "a_b\n")
	expect(t, slug("--separator=hyphen", "a b"), exitOK, "a-b\n")
	expect(t, slug("-s_", "a", "b"), exitOK, "a_b\n")
}

func TestMaxLengthOption(t *testing.T) {
	expect(t, slug("--max-length", "20", "A very long article title here"), exitOK, "a-very-long-article\n")
	expect(t, slug("-m3", "abcdef"), exitOK, "abc\n")
	expect(t, slug("-m", "+5", "abcdefgh"), exitOK, "abcde\n")
	expect(t, slug("-m", "0000000000000000000000005", "abcdefgh"), exitOK, "abcde\n")
	expect(t, slug("-m", "18446744073709551615", "hi"), exitOK, "hi\n")
}

func TestUnicodeAndKeepCaseOptions(t *testing.T) {
	expect(t, slug("--unicode", "Привет мир"), exitOK, "привет-мир\n")
	expect(t, slug("Привет мир"), exitOK, "privet-mir\n")
	expect(t, slug("--keep-case", "Hello World"), exitOK, "Hello-World\n")
	expect(t, slug("-ku", "Ab"), exitOK, "Ab\n")
	expect(t, slug("Hi", "-k"), exitOK, "Hi\n")
}

func TestJSONOutput(t *testing.T) {
	expect(t, slug("--json", "Crème Brûlée & Co."), exitOK, `{"input":"Crème Brûlée & Co.","slug":"creme-brulee-co"}`+"\n")
	// Only quotes, backslashes and control characters are escaped.
	expect(t, slug("--json", "<a&b> \"q\" \\ \t\x01\u2028"), exitOK,
		`{"input":"<a&b> \"q\" \\ \t\u0001`+"\u2028"+`","slug":"a-b-q"}`+"\n")
}

func TestEmptySlugExits1(t *testing.T) {
	for _, in := range []string{"!!!", "", "🎉🔥"} {
		got := slug(in)
		expect(t, got, exitEmpty, "")
		if want := "slug: no letters or digits in '" + in + "'\n"; got.stderr != want {
			t.Errorf("stderr %q, want %q", got.stderr, want)
		}
	}
}

func TestEmptySlugInJSON(t *testing.T) {
	expect(t, slug("--json", "..."), exitEmpty, `{"input":"...","slug":"","error":"no letters or digits"}`+"\n")
}

func TestBadUsageExits2(t *testing.T) {
	cases := []struct {
		argv   []string
		stderr string
	}{
		{nil, "slug: missing TEXT (try 'slug --help')\n"},
		{[]string{"-k"}, "slug: missing TEXT (try 'slug --help')\n"},
		{[]string{"--separator", ".", "hi"}, "slug: --separator must be - or _, not '.'\n"},
		{[]string{"-s=_", "hi"}, "slug: --separator must be - or _, not '=_'\n"},
		{[]string{"--stdin", "hi"}, "slug: give TEXT or --stdin, not both\n"},
		{[]string{"--max-length", "abc", "hi"}, "error: invalid value 'abc' for '--max-length <N>': expected a number\n"},
		{[]string{"--max-length", "-1", "hi"}, "error: invalid value '-1' for '--max-length <N>': expected a number\n"},
		{[]string{"-m", " 5", "hi"}, "error: invalid value ' 5' for '--max-length <N>': expected a number\n"},
		{[]string{"-m", "18446744073709551616", "hi"}, "error: invalid value '18446744073709551616' for '--max-length <N>': expected a number at most 18446744073709551615\n"},
		{[]string{"--no-such-flag", "hi"}, "error: unexpected argument '--no-such-flag' found\n\n  tip: to pass '--no-such-flag' as a value, use '-- --no-such-flag'\n"},
		{[]string{"-kx", "hi"}, "error: unexpected argument '-x' found\n"},
		{[]string{"--bogus=1", "hi"}, "error: unexpected argument '--bogus' found\n"},
		{[]string{"--max-length"}, "error: a value is required for '--max-length <N>' but none was supplied\n"},
		{[]string{"-s"}, "error: a value is required for '--separator <SEP>' but none was supplied\n"},
		{[]string{"-s", "_", "-s", "-", "a"}, "error: the argument '--separator <SEP>' cannot be used multiple times\n"},
		{[]string{"--json=true", "hi"}, "error: unexpected value 'true' for '--json' found; no more were expected\n"},
	}
	for _, c := range cases {
		got := slug(c.argv...)
		if got.code != exitUsage || got.stdout != "" || !strings.HasPrefix(got.stderr, c.stderr) {
			t.Errorf("slug %q: exit %d stdout %q stderr %q; want exit 2 and stderr starting %q", c.argv, got.code, got.stdout, got.stderr, c.stderr)
		}
		if strings.HasPrefix(got.stderr, "error: ") && !strings.HasSuffix(got.stderr, "\n\nUsage: slug [OPTIONS] [TEXT]...\n\nFor more information, try '--help'.\n") {
			t.Errorf("slug %q: stderr %q lacks the usage footer", c.argv, got.stderr)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	got := slug("--help")
	if got.code != exitOK || got.stdout != helpText || !strings.Contains(got.stdout, "Usage: slug [OPTIONS] [TEXT]...") ||
		!strings.Contains(got.stdout, "--max-length") || !strings.Contains(got.stdout, "--json") {
		t.Errorf("--help: %+v", got)
	}
	expect(t, slug("--version"), exitOK, "0.1.0\n")
	expect(t, slug("-V", "x"), exitOK, "0.1.0\n")
	// Help and version act when read, before later arguments and value checks.
	expect(t, slug("-m", "abc", "--help"), exitOK, helpText)
	expect(t, slug("-h", "--bogus"), exitOK, helpText)
	expect(t, slug("--version", "--help"), exitOK, "0.1.0\n")
	if got := slug("--bogus", "-h"); got.code != exitUsage {
		t.Errorf("--bogus -h: exit %d", got.code)
	}
}

func TestDoubleDashEndsOptions(t *testing.T) {
	expect(t, slug("--", "-k", "x"), exitOK, "k-x\n")
	expect(t, slug("a", "--", "--", "b"), exitOK, "a-b\n")
	expect(t, slug("-s", "--json", "abc"), exitUsage, "")
}

func TestStdinSlugsEachLine(t *testing.T) {
	expect(t, runWith("One Title\n\nŁódź Story\r\n", "--stdin"), exitOK, "one-title\nlodz-story\n")
	expect(t, runWith("last", "--stdin"), exitOK, "last\n")
	expect(t, runWith("", "--stdin"), exitOK, "")
	// Only ASCII whitespace other than \v is trimmed from the end of a line.
	expect(t, runWith("  lead \t\f\r\na\v\n", "--stdin", "--json"), exitOK,
		`{"input":"  lead","slug":"lead"}`+"\n"+`{"input":"a\u000b","slug":"a"}`+"\n")
}

func TestStdinExits1WhenAnyLineIsEmpty(t *testing.T) {
	expect(t, runWith("Good\n???\nAlso Good\n", "--stdin", "--json"), exitEmpty,
		`{"input":"Good","slug":"good"}`+"\n"+`{"input":"???","slug":"","error":"no letters or digits"}`+"\n"+`{"input":"Also Good","slug":"also-good"}`+"\n")
}

func TestStdinMustBeUTF8(t *testing.T) {
	got := runWith("a\xffb\n", "--stdin")
	if got.code != exitUsage || got.stderr != "slug: standard input is not UTF-8\n" {
		t.Errorf("%+v", got)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestOutputFailureExits1(t *testing.T) {
	var errOut bytes.Buffer
	if code := run([]string{"hello"}, strings.NewReader(""), failingWriter{}, &errOut); code != exitEmpty {
		t.Errorf("exit %d, want 1", code)
	}
}

func TestInvalidUTF8Arguments(t *testing.T) {
	cases := map[string]string{
		"\xff\xfe":         "��",
		"\xe2\x82x":        "�x",
		"\xed\xa0\x80":     "���",
		"\xf0\x9f\x8e":     "�",
		"ok\xc0\xafé":      "ok��é",
		"Crème":            "Crème",
		"\xf4\x90\x80\x80": "����",
	}
	for in, want := range cases {
		if got := toValidUTF8(in); got != want {
			t.Errorf("toValidUTF8(%q) = %q, want %q", in, got, want)
		}
	}
}
