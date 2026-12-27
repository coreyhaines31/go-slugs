package slugs

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"testing"
)

// TestASCIISpellingMatchesBloodTables checks the tables against
// testdata/ascii_spelling.tsv, which the blood-slugs reference generated for
// every Unicode scalar value. It fails on a missing, extra or changed record.
func TestASCIISpellingMatchesBloodTables(t *testing.T) {
	f, err := os.Open("testdata/ascii_spelling.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	base := map[rune]string{}                       // spelling with prev 0
	withPrev := map[[2]rune]string{}                // spellings that depend on prev
	prevs := []rune{0x03B1, 0x03B5, 0x03B7, 0x03BF} // the Greek vowels digraphs follow
	sc := bufio.NewScanner(f)
	for line := 1; sc.Scan(); line++ {
		text := sc.Text()
		if strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Split(text, "\t")
		if len(fields) != 3 {
			t.Fatalf("line %d: want 3 fields, got %q", line, text)
		}
		code, err1 := strconv.ParseUint(fields[0], 16, 32)
		prev, err2 := strconv.ParseUint(fields[1], 16, 32)
		if err1 != nil || err2 != nil {
			t.Fatalf("line %d: bad code point in %q", line, text)
		}
		if prev == 0 {
			base[rune(code)] = fields[2]
		} else {
			withPrev[[2]rune{rune(code), rune(prev)}] = fields[2]
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if n := len(base) + len(withPrev); n != 1035 {
		t.Fatalf("read %d records, want the 1035 blood-slugs generated", n)
	}

	for c := rune(0); c <= 0x10FFFF; c++ {
		if c >= 0xD800 && c <= 0xDFFF {
			continue
		}
		want, wantOK := base[c]
		got, gotOK := ASCIISpelling(c, 0)
		if got != want || gotOK != wantOK {
			t.Errorf("ASCIISpelling(U+%04X, 0) = %q, %v; want %q, %v", c, got, gotOK, want, wantOK)
		}
		for _, p := range prevs {
			w, ok := withPrev[[2]rune{c, p}]
			if !ok {
				w, ok = want, wantOK
			}
			g, gok := ASCIISpelling(c, p)
			if g != w || gok != ok {
				t.Errorf("ASCIISpelling(U+%04X, U+%04X) = %q, %v; want %q, %v", c, p, g, gok, w, ok)
			}
		}
	}
	if _, ok := ASCIISpelling(-1, 0); ok {
		t.Error("ASCIISpelling(-1) must not be covered")
	}
}
