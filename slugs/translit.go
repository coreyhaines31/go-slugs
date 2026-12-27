package slugs

// Transliteration tables, written for blood-slugs from the Unicode code charts
// (see NOTICE). Every lookup takes a lowercase code point (callers lower it with
// unicode.ToLower first) and returns its lowercase ASCII spelling.
//
// The Latin block strings hold one base letter per code point, so upper and
// lower forms both land on the same letter. '?' marks a code point with a
// multi-letter spelling (handled in latinSpecial) and '-' marks a symbol.

// latin1 covers U+00C0..U+00FF, one entry per code point.
const latin1 = "aaaaaa?ceeeeiiiidnooooo-ouuuuy??aaaaaa?ceeeeiiiidnooooo-ouuuuy?y"

// latinExtA covers U+0100..U+017F (Latin Extended-A), one entry per code point.
const latinExtA = "aaaaaaccccccccddddeeeeeeeeeegggggggghhhhiiiiiiiiii??jjkkkllllllllllnnnnnnn??oooooo??rrrrrrssssssssttttttuuuuuuuuuuuuwwyyyzzzzzzs"

// latinExtAdditional covers U+1E00..U+1E95 (Latin Extended Additional), one
// entry per upper/lower pair.
const latinExtAdditional = "abbbcdddddeeeeefghhhhhiikkkllllmmmnnnnoooopprrrrsssssttttuuuuuvvwwwwwxxyzzz"

// ASCIISpelling returns the ASCII spelling of the lowercase code point c, for
// callers building their own rules. ok is false when no table covers c. A
// covered letter can spell as "", such as the Cyrillic soft sign. prev is the
// previous lowercase code point (0 at the start), which Greek vowel digraphs
// need: ASCIISpelling('υ', 'ο') is "u".
func ASCIISpelling(c, prev rune) (spelling string, ok bool) {
	switch {
	case c < 0:
		return "", false
	case c < 0x80:
		if isASCIIAlnum(c) {
			return string(c), true
		}
		return "", false
	case c < 0x0250:
		return latin(c)
	case c >= 0x0370 && c < 0x0400:
		return greek(c, prev)
	case c >= 0x0400 && c < 0x0530:
		return cyrillic(c)
	case c >= 0x1E00 && c < 0x1F00:
		return latinExtAdditionalLetter(c)
	case c >= 0x1F00 && c < 0x2000:
		return greekExtended(c, prev)
	case c >= 0x0250 && c < 0x02B0:
		return ipa(c)
	}
	return digitOrFullwidth(c)
}

func isASCIIAlnum(c rune) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// tableLetter returns entry i of a block string; ok is false for a symbol entry.
func tableLetter(table string, i rune) (string, bool) {
	b := table[i]
	if b == '-' {
		return "", false
	}
	return string(rune(b)), true
}

// latin covers Latin-1 Supplement, Latin Extended-A and Latin Extended-B.
func latin(c rune) (string, bool) {
	if s, ok := latinSpecial(c); ok {
		return s, true
	}
	switch {
	case c >= 0xC0 && c <= 0xFF:
		return tableLetter(latin1, c-0xC0)
	case c >= 0x0100 && c <= 0x017F:
		return tableLetter(latinExtA, c-0x0100)
	case c >= 0x0180:
		return latinExtB(c)
	}
	return latin1Symbol(c)
}

// latinSpecial covers Latin letters that spell as more than one ASCII letter.
func latinSpecial(c rune) (string, bool) {
	switch c {
	case 0x00C6, 0x00E6:
		return "ae", true
	case 0x00DE, 0x00FE:
		return "th", true
	case 0x00DF:
		return "ss", true
	case 0x0132, 0x0133:
		return "ij", true
	case 0x014A, 0x014B:
		return "ng", true
	case 0x0152, 0x0153:
		return "oe", true
	case 0x01C4, 0x01C5, 0x01C6:
		return "dz", true
	case 0x01C7, 0x01C8, 0x01C9:
		return "lj", true
	case 0x01CA, 0x01CB, 0x01CC:
		return "nj", true
	case 0x01E2, 0x01E3, 0x01FC, 0x01FD:
		return "ae", true
	case 0x01F1, 0x01F2, 0x01F3:
		return "dz", true
	}
	return "", false
}

// latin1Symbol covers letter-like characters in U+0080..U+00BF: ordinal
// indicators, the micro sign and superscript digits.
func latin1Symbol(c rune) (string, bool) {
	switch c {
	case 0x00AA:
		return "a", true
	case 0x00BA:
		return "o", true
	case 0x00B5:
		return "u", true
	case 0x00B9:
		return "1", true
	case 0x00B2:
		return "2", true
	case 0x00B3:
		return "3", true
	}
	return "", false
}

// latinExtB covers Latin Extended-B (U+0180..U+024F), lowercase forms.
func latinExtB(c rune) (string, bool) {
	switch c {
	case 0x0180, 0x0183:
		return "b", true
	case 0x0188:
		return "c", true
	case 0x018C:
		return "d", true
	case 0x0192:
		return "f", true
	case 0x0199:
		return "k", true
	case 0x019A:
		return "l", true
	case 0x019E:
		return "n", true
	case 0x01A1:
		return "o", true
	case 0x01A5:
		return "p", true
	case 0x01AB, 0x01AD:
		return "t", true
	case 0x01B0:
		return "u", true
	case 0x01B4:
		return "y", true
	case 0x01B6:
		return "z", true
	case 0x01CE, 0x01DF, 0x01E1, 0x01FB, 0x0201, 0x0203, 0x0227:
		return "a", true
	case 0x01D0, 0x0209, 0x020B:
		return "i", true
	case 0x01D2, 0x01EB, 0x01ED, 0x01FF, 0x020D, 0x020F, 0x022B, 0x022D, 0x022F, 0x0231:
		return "o", true
	case 0x01D4, 0x01D6, 0x01D8, 0x01DA, 0x01DC, 0x0215, 0x0217:
		return "u", true
	case 0x01DD, 0x0205, 0x0207, 0x0229:
		return "e", true
	case 0x01E5, 0x01E7, 0x01F5:
		return "g", true
	case 0x01E9:
		return "k", true
	case 0x01F0, 0x0237:
		return "j", true
	case 0x01F9:
		return "n", true
	case 0x0211, 0x0213:
		return "r", true
	case 0x0219:
		return "s", true
	case 0x021B:
		return "t", true
	case 0x021F:
		return "h", true
	case 0x0233:
		return "y", true
	}
	return "", false
}

// ipa covers IPA Extensions that are lowercase forms of African and
// Azerbaijani letters.
func ipa(c rune) (string, bool) {
	switch c {
	case 0x0253:
		return "b", true
	case 0x0254:
		return "o", true
	case 0x0257:
		return "d", true
	case 0x0259, 0x025B:
		return "e", true
	case 0x0263:
		return "g", true
	case 0x0268:
		return "i", true
	case 0x0272:
		return "n", true
	case 0x0289:
		return "u", true
	case 0x0292:
		return "z", true
	}
	return "", false
}

// latinExtAdditionalLetter covers Latin Extended Additional (U+1E00..U+1EFF),
// including Vietnamese.
func latinExtAdditionalLetter(c rune) (string, bool) {
	if c <= 0x1E95 {
		return tableLetter(latinExtAdditional, (c-0x1E00)/2)
	}
	switch c {
	case 0x1E96:
		return "h", true
	case 0x1E97:
		return "t", true
	case 0x1E98:
		return "w", true
	case 0x1E99:
		return "y", true
	case 0x1E9A:
		return "a", true
	case 0x1E9B:
		return "s", true
	case 0x1E9E, 0x1E9F:
		return "ss", true
	}
	switch {
	case c >= 0x1EA0 && c <= 0x1EB7:
		return "a", true
	case c >= 0x1EB8 && c <= 0x1EC7:
		return "e", true
	case c >= 0x1EC8 && c <= 0x1ECB:
		return "i", true
	case c >= 0x1ECC && c <= 0x1EE3:
		return "o", true
	case c >= 0x1EE4 && c <= 0x1EF1:
		return "u", true
	case c >= 0x1EF2 && c <= 0x1EF9:
		return "y", true
	}
	return "", false
}

// cyrillicLetters holds the lowercase Cyrillic letters of Russian, Ukrainian,
// Belarusian, Bulgarian, Serbian, Macedonian and Kazakh, with one Russian-based
// table. The hard and soft signs spell as nothing.
var cyrillicLetters = map[rune]string{
	0x0430: "a",
	0x0431: "b",
	0x0432: "v",
	0x0433: "g",
	0x0434: "d",
	0x0435: "e",
	0x0436: "zh",
	0x0437: "z",
	0x0438: "i",
	0x0439: "y",
	0x043A: "k",
	0x043B: "l",
	0x043C: "m",
	0x043D: "n",
	0x043E: "o",
	0x043F: "p",
	0x0440: "r",
	0x0441: "s",
	0x0442: "t",
	0x0443: "u",
	0x0444: "f",
	0x0445: "kh",
	0x0446: "ts",
	0x0447: "ch",
	0x0448: "sh",
	0x0449: "shch",
	0x044A: "",
	0x044B: "y",
	0x044C: "",
	0x044D: "e",
	0x044E: "yu",
	0x044F: "ya",
	0x0450: "e",
	0x0451: "yo",
	0x0452: "dj",
	0x0453: "gj",
	0x0454: "ye",
	0x0455: "dz",
	0x0456: "i",
	0x0457: "yi",
	0x0458: "j",
	0x0459: "lj",
	0x045A: "nj",
	0x045B: "c",
	0x045C: "kj",
	0x045D: "i",
	0x045E: "u",
	0x045F: "dz",
	0x0491: "g",
	0x0493: "gh",
	0x049B: "q",
	0x04A3: "ng",
	0x04AF: "u",
	0x04B1: "u",
	0x04BB: "h",
	0x04D9: "a",
	0x04E9: "o",
}

func cyrillic(c rune) (string, bool) {
	s, ok := cyrillicLetters[c]
	return s, ok
}

// greekLetters holds lowercase Greek and Coptic letters, after a simplified
// ELOT 743.
var greekLetters = map[rune]string{
	0x03B1: "a", 0x03AC: "a",
	0x03B2: "v",
	0x03B3: "g",
	0x03B4: "d",
	0x03B5: "e", 0x03AD: "e",
	0x03B6: "z",
	0x03B7: "i", 0x03AE: "i",
	0x03B8: "th",
	0x03B9: "i", 0x03AF: "i", 0x03CA: "i", 0x0390: "i",
	0x03BA: "k",
	0x03BB: "l",
	0x03BC: "m",
	0x03BD: "n",
	0x03BE: "x",
	0x03BF: "o", 0x03CC: "o",
	0x03C0: "p",
	0x03C1: "r",
	0x03C2: "s", 0x03C3: "s",
	0x03C4: "t",
	0x03C5: "y", 0x03CD: "y", 0x03CB: "y", 0x03B0: "y",
	0x03C6: "f",
	0x03C7: "ch",
	0x03C8: "ps",
	0x03C9: "o", 0x03CE: "o",
}

// greek spells a lowercase Greek letter. The vowel digraph ου spells "ou",
// and αυ, ευ, ηυ spell "av", "ev", "iv".
func greek(c, prev rune) (string, bool) {
	if c == 0x03C5 || c == 0x03CD {
		switch prev {
		case 0x03BF:
			return "u", true
		case 0x03B1, 0x03B5, 0x03B7:
			return "v", true
		}
	}
	s, ok := greekLetters[c]
	return s, ok
}

// greekExtendedBases maps the Greek Extended letters from U+1F70 up to their
// base vowel or consonant.
var greekExtendedBases = map[rune]rune{
	0x1F70: 0x03B1, 0x1F71: 0x03B1, 0x1F80: 0x03B1, 0x1F81: 0x03B1, 0x1F82: 0x03B1, 0x1F83: 0x03B1, 0x1F84: 0x03B1, 0x1F85: 0x03B1, 0x1F86: 0x03B1, 0x1F87: 0x03B1, 0x1FB0: 0x03B1, 0x1FB1: 0x03B1, 0x1FB2: 0x03B1, 0x1FB3: 0x03B1, 0x1FB4: 0x03B1, 0x1FB6: 0x03B1, 0x1FB7: 0x03B1,
	0x1F72: 0x03B5, 0x1F73: 0x03B5,
	0x1F74: 0x03B7, 0x1F75: 0x03B7, 0x1F90: 0x03B7, 0x1F91: 0x03B7, 0x1F92: 0x03B7, 0x1F93: 0x03B7, 0x1F94: 0x03B7, 0x1F95: 0x03B7, 0x1F96: 0x03B7, 0x1F97: 0x03B7, 0x1FC2: 0x03B7, 0x1FC3: 0x03B7, 0x1FC4: 0x03B7, 0x1FC6: 0x03B7, 0x1FC7: 0x03B7,
	0x1F76: 0x03B9, 0x1F77: 0x03B9, 0x1FD0: 0x03B9, 0x1FD1: 0x03B9, 0x1FD2: 0x03B9, 0x1FD3: 0x03B9, 0x1FD6: 0x03B9, 0x1FD7: 0x03B9,
	0x1F78: 0x03BF, 0x1F79: 0x03BF,
	0x1F7A: 0x03C5, 0x1F7B: 0x03C5, 0x1FE0: 0x03C5, 0x1FE1: 0x03C5, 0x1FE2: 0x03C5, 0x1FE3: 0x03C5, 0x1FE6: 0x03C5, 0x1FE7: 0x03C5,
	0x1FE4: 0x03C1, 0x1FE5: 0x03C1,
	0x1F7C: 0x03C9, 0x1F7D: 0x03C9, 0x1FA0: 0x03C9, 0x1FA1: 0x03C9, 0x1FA2: 0x03C9, 0x1FA3: 0x03C9, 0x1FA4: 0x03C9, 0x1FA5: 0x03C9, 0x1FA6: 0x03C9, 0x1FA7: 0x03C9, 0x1FF2: 0x03C9, 0x1FF3: 0x03C9, 0x1FF4: 0x03C9, 0x1FF6: 0x03C9, 0x1FF7: 0x03C9,
}

// greekExtended spells polytonic Greek (U+1F00..U+1FFF): each letter takes the
// spelling of its base vowel or consonant.
func greekExtended(c, prev rune) (string, bool) {
	var base rune
	if c < 0x1F70 {
		// Rows of eight: α, ε, η, ι, ο, υ, ω, two rows each.
		bases := [...]rune{0x03B1, 0x03B5, 0x03B7, 0x03B9, 0x03BF, 0x03C5, 0x03C9}
		if row := (c - 0x1F00) / 16; int(row) < len(bases) {
			base = bases[row]
		}
	} else {
		base = greekExtendedBases[c]
	}
	if base == 0 {
		return "", false
	}
	return greek(base, prev)
}

// digitOrFullwidth covers non-ASCII decimal digits and fullwidth Latin letters
// and digits.
func digitOrFullwidth(c rune) (string, bool) {
	switch {
	case c >= 0x0660 && c <= 0x0669:
		return string('0' + c - 0x0660), true
	case c >= 0x06F0 && c <= 0x06F9:
		return string('0' + c - 0x06F0), true
	case c >= 0x0966 && c <= 0x096F:
		return string('0' + c - 0x0966), true
	case c >= 0xFF10 && c <= 0xFF19:
		return string('0' + c - 0xFF10), true
	case c >= 0xFF41 && c <= 0xFF5A:
		return string('a' + c - 0xFF41), true
	}
	return "", false
}
