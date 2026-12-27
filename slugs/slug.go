// Package slugs turns a title into a URL slug, including accented Latin
// letters and non-Latin scripts.
//
// It lowercases, trims, turns whitespace and punctuation into one separator,
// collapses repeats, strips separators from both ends, and spells Latin,
// Cyrillic and Greek letters in ASCII:
//
//	slugs.Slugify("Crème Brûlée & Co.") // "creme-brulee-co"
//	slugs.Slugify("Привет мир")         // "privet-mir"
//
// No function fails or panics: empty input, punctuation-only input, emoji and
// very long input all return a string, which is empty when the input has no
// letters or digits. Invalid UTF-8 bytes count as U+FFFD, which ends a word.
package slugs

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Separator is the character placed between words in a slug. The zero value
// is Hyphen.
type Separator uint8

const (
	// Hyphen separates words with "-".
	Hyphen Separator = iota
	// Underscore separates words with "_".
	Underscore
)

// Text returns the separator as text: "-" or "_".
func (s Separator) Text() string {
	return string(s.Byte())
}

// Byte returns the separator as one ASCII byte: '-' or '_'. Values other than
// Hyphen and Underscore act as Hyphen.
func (s Separator) Byte() byte {
	if s == Underscore {
		return '_'
	}
	return '-'
}

// Options control how SlugifyWith builds a slug. The zero value gives the
// defaults: lowercase ASCII, hyphens, no length limit.
type Options struct {
	// Separator is the character between words.
	Separator Separator
	// MaxLength is the longest slug, in characters (Unicode scalar values);
	// 0 means no limit. A slug is cut at the last separator that fits, or
	// mid-word when one word is too long, and never ends in a separator.
	MaxLength uint64
	// KeepCase keeps upper-case letters instead of lowering them.
	KeepCase bool
	// Unicode keeps letters and digits of every script as Unicode instead of
	// transliterating them to ASCII.
	Unicode bool
}

// Slugify returns the URL slug of text with the default options: lowercase
// ASCII words joined by hyphens.
func Slugify(text string) string {
	return SlugifyWith(text, Options{})
}

// What one code point contributes to a slug.
type pieceKind uint8

const (
	// pieceWord appends letters or digits to the current word.
	pieceWord pieceKind = iota
	// pieceMark is a combining mark, kept in Unicode mode after a letter.
	pieceMark
	// pieceSilent contributes nothing and does not end the word.
	pieceSilent
	// pieceBreak ends the word: whitespace, punctuation, symbols, emoji and
	// letters with no spelling.
	pieceBreak
)

// SlugifyWith returns the URL slug of text built with options. The result is
// empty when text has no letters or digits.
func SlugifyWith(text string, options Options) string {
	sep := options.Separator.Text()
	var out strings.Builder
	pending := false
	var prev rune
	for _, c := range text {
		lower := unicode.ToLower(c)
		kind, word := piece(c, lower, prev, options)
		switch kind {
		case pieceWord:
			if word != "" {
				if pending && out.Len() > 0 {
					out.WriteString(sep)
				}
				out.WriteString(word)
				pending = false
			}
		case pieceMark:
			if !pending && out.Len() > 0 {
				out.WriteRune(c)
			}
		case pieceBreak:
			pending = true
		}
		prev = lower
	}
	if options.MaxLength > 0 {
		return cut(out.String(), options.MaxLength, options.Separator.Byte())
	}
	return out.String()
}

// Transliterate returns text with every letter the tables cover spelled in
// ASCII, keeping case, spacing and ASCII punctuation. Other non-ASCII
// characters are dropped, and non-ASCII whitespace becomes a space.
// Transliterate("Łódź") is "Lodz".
func Transliterate(text string) string {
	var out strings.Builder
	var prev rune
	for _, c := range text {
		lower := unicode.ToLower(c)
		if c < utf8.RuneSelf {
			out.WriteRune(c)
		} else if w, ok := ASCIISpelling(lower, prev); ok {
			out.WriteString(cased(w, c != lower))
		} else if unicode.IsSpace(c) {
			out.WriteByte(' ')
		}
		prev = lower
	}
	return out.String()
}

// piece classifies c, whose lowercase form is lower.
func piece(c, lower, prev rune, options Options) (pieceKind, string) {
	if isSilent(c) {
		return pieceSilent, ""
	}
	if isCombiningMark(c) {
		if options.Unicode {
			return pieceMark, ""
		}
		return pieceSilent, ""
	}
	if options.Unicode && c >= utf8.RuneSelf {
		if isAlphanumeric(c) {
			if options.KeepCase {
				return pieceWord, string(c)
			}
			return pieceWord, string(lower)
		}
		return pieceBreak, ""
	}
	if w, ok := ASCIISpelling(lower, prev); ok {
		if options.KeepCase {
			return pieceWord, cased(w, c != lower)
		}
		return pieceWord, w
	}
	return pieceBreak, ""
}

// isAlphanumeric reports whether c is alphabetic or numeric in the Unicode
// sense: a letter, a number, or a mark with the Other_Alphabetic property
// (such as a Devanagari vowel sign).
func isAlphanumeric(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsNumber(c) || unicode.Is(unicode.Other_Alphabetic, c)
}

// cased returns the ASCII word w with its first letter in upper case when
// upper is set.
func cased(w string, upper bool) string {
	if !upper || w == "" {
		return w
	}
	first := w[0]
	if first >= 'a' && first <= 'z' {
		first -= 'a' - 'A'
	}
	return string(first) + w[1:]
}

// isSilent reports characters that vanish without splitting a word:
// apostrophes, the soft hyphen, zero-width characters and variation selectors.
func isSilent(c rune) bool {
	return c == 0x27 || c == 0x2019 || c == 0x02BC || c == 0x00AD ||
		(c >= 0x200B && c <= 0x200D) || c == 0x2060 || c == 0xFEFF ||
		(c >= 0xFE00 && c <= 0xFE0F) || (c >= 0xE0100 && c <= 0xE01EF)
}

// isCombiningMark reports combining diacritical marks, as found in decomposed
// (NFD) text.
func isCombiningMark(c rune) bool {
	return (c >= 0x0300 && c <= 0x036F) || (c >= 0x1AB0 && c <= 0x1AFF) ||
		(c >= 0x1DC0 && c <= 0x1DFF) || (c >= 0x20D0 && c <= 0x20FF) ||
		(c >= 0xFE20 && c <= 0xFE2F)
}

// cut returns s cut to at most max characters, at the last separator that
// fits when there is one, without a trailing separator.
func cut(s string, max uint64, sep byte) string {
	end := len(s)
	var n uint64
	for i := range s {
		if n == max {
			end = i
			break
		}
		n++
	}
	if end == len(s) {
		return s
	}
	// The cut falls inside the slug: keep whole words when one fits.
	if s[end] != sep {
		back := end
		for back > 0 && s[back-1] != sep {
			back--
		}
		if back > 0 {
			end = back
		}
	}
	for end > 0 && s[end-1] == sep {
		end--
	}
	return s[:end]
}
