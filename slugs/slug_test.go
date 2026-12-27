package slugs

import (
	"strings"
	"testing"
)

type slugCase struct {
	in, want string
}

func checkSlugs(t *testing.T, options Options, cases []slugCase) {
	t.Helper()
	for _, c := range cases {
		if got := SlugifyWith(c.in, options); got != c.want {
			t.Errorf("SlugifyWith(%q, %+v) = %q, want %q", c.in, options, got, c.want)
		}
	}
}

func TestLowercasesTrimsAndJoinsWithHyphens(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Hello World", "hello-world"},
		{"  Hello   World  ", "hello-world"},
		{"\tTabs\nand\r\nnewlines ", "tabs-and-newlines"},
		{"Release 2.0 is here", "release-2-0-is-here"},
	})
}

func TestPunctuationAndRepeatedSeparatorsCollapse(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Hello, World!", "hello-world"},
		{"a -- b __ c", "a-b-c"},
		{"---Leading and trailing---", "leading-and-trailing"},
		{"C++ / C# & Rust?!", "c-c-rust"},
		{"one...two///three", "one-two-three"},
	})
}

func TestApostrophesJoin(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Don't Stop", "dont-stop"},
		{"It’s a Rock’n’Roll Night", "its-a-rocknroll-night"},
	})
}

func TestAccentedLatin(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Crème Brûlée & Co.", "creme-brulee-co"},
		{"Ça va? Où es-tu?", "ca-va-ou-es-tu"},
		{"Ñandú señor", "nandu-senor"},
		{"Árvíztűrő tükörfúrógép", "arvizturo-tukorfurogep"},
		{"Şişli Çarşı İstanbul ılık", "sisli-carsi-istanbul-ilik"},
		{"Bucureşti Ţară Ștefan Țară", "bucuresti-tara-stefan-tara"},
		{"Tiếng Việt có dấu", "tieng-viet-co-dau"},
	})
}

func TestLigaturesAndSpecialLatin(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Ærø", "aero"},
		{"Œuvre æther", "oeuvre-aether"},
		{"Þórshöfn Ðað", "thorshofn-dad"},
		{"Ĳsselmeer", "ijsselmeer"},
		{"Øresund Ħal Đorđe", "oresund-hal-dorde"},
	})
}

func TestSharpS(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Straße", "strasse"},
		{"STRAẞE", "strasse"},
		{"Grüße aus Köln", "grusse-aus-koln"},
	})
}

func TestPolish(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Łódź", "lodz"},
		{"Zażółć gęślą jaźń", "zazolc-gesla-jazn"},
		{"ŁÓDŹ", "lodz"},
	})
}

func TestCyrillic(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Привет мир", "privet-mir"},
		{"Щука и ёж", "shchuka-i-yozh"},
		{"Объявление", "obyavlenie"},
		{"Київ, Україна", "kiyiv-ukrayina"},
		{"Београд Љубљана", "beograd-ljubljana"},
	})
}

func TestGreek(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Καλημέρα κόσμε", "kalimera-kosme"},
		{"Αθήνα", "athina"},
		{"Ευρώπη", "evropi"},
		{"Ουρανός", "ouranos"},
		{"ψυχή", "psychi"},
		// Polytonic letters take their base letter, digraphs included.
		{"Ἀθῆναι", "athinai"},
		{"εὐχή", "evchi"},
	})
}

func TestScriptsWithoutTableEndTheWord(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"東京タワー", ""},
		{"Tokyo 東京 Tower", "tokyo-tower"},
		{"abc東def", "abc-def"},
		{"שלום world", "world"},
		{"مرحبا ٢٠٢٦", "2026"},
	})
}

func TestEmojiAndSymbolsSeparate(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"I ❤️ NY", "i-ny"},
		{"🎉🎉 Party 🎉 Time 🎉", "party-time"},
		{"👨‍👩‍👧 family", "family"},
		{"100% → 200°", "100-200"},
	})
}

func TestEmptyResults(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"", ""},
		{"   \t\n ", ""},
		{"!!!---???...", ""},
		{"🎉🔥💯", ""},
		{"''’", ""},
	})
}

func TestDecomposedAccentsDroppedInASCII(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"Cre\u0300me bru\u0302le\u0301e", "creme-brulee"},
	})
}

func TestInvalidUTF8EndsTheWord(t *testing.T) {
	checkSlugs(t, Options{}, []slugCase{
		{"a\xffb", "a-b"},
		{"\xff\xfe", ""},
	})
}

func TestUnderscoreSeparator(t *testing.T) {
	checkSlugs(t, Options{Separator: Underscore}, []slugCase{
		{"Hello, World!", "hello_world"},
		{"snake-case-input here", "snake_case_input_here"},
		{"__a__b__", "a_b"},
	})
}

func TestKeepCase(t *testing.T) {
	checkSlugs(t, Options{KeepCase: true}, []slugCase{
		{"Hello World", "Hello-World"},
		{"Crème Brûlée", "Creme-Brulee"},
		{"Привет Мир", "Privet-Mir"},
		{"Æsir Øl", "Aesir-Ol"},
		{"Жук", "Zhuk"},
	})
}

func TestMaxLengthCutsAtSeparator(t *testing.T) {
	checkSlugs(t, Options{MaxLength: 20}, []slugCase{
		{"A very long article title here", "a-very-long-article"},
		{"short", "short"},
		{"exactly-twenty-chars", "exactly-twenty-chars"},
		{"exactly twenty chars and more", "exactly-twenty-chars"},
	})
	checkSlugs(t, Options{MaxLength: 4}, []slugCase{{"one two", "one"}})
	checkSlugs(t, Options{MaxLength: 3}, []slugCase{{"one two", "one"}})
	checkSlugs(t, Options{MaxLength: 5}, []slugCase{{"supercalifragilistic", "super"}})
	checkSlugs(t, Options{MaxLength: 1}, []slugCase{{"a b c", "a"}})
	checkSlugs(t, Options{MaxLength: 1, Separator: Underscore}, []slugCase{{"ab c", "a"}})
}

func TestMaxLengthCountsCharactersInUnicodeMode(t *testing.T) {
	checkSlugs(t, Options{Unicode: true, MaxLength: 6}, []slugCase{{"Привет мир", "привет"}})
	checkSlugs(t, Options{Unicode: true, MaxLength: 8}, []slugCase{{"Привет мир", "привет"}})
	checkSlugs(t, Options{Unicode: true, MaxLength: 2}, []slugCase{{"東京タワー", "東京"}})
}

func TestUnicodeModeKeepsEveryScript(t *testing.T) {
	checkSlugs(t, Options{Unicode: true}, []slugCase{
		{"Привет мир", "привет-мир"},
		{"Crème Brûlée & Co.", "crème-brûlée-co"},
		{"東京タワー 2026", "東京タワー-2026"},
		{"Καλημέρα, κόσμε!", "καλημέρα-κόσμε"},
		{"I ❤️ Straße", "i-straße"},
		// Numbers and Other_Alphabetic vowel signs count; a nukta does not.
		{"½ x²", "½-x²"},
		{"क़िताब", "क-िताब"},
	})
	checkSlugs(t, Options{Unicode: true, KeepCase: true}, []slugCase{{"Привет мир", "Привет-мир"}})
}

func TestUnicodeModeKeepsCombiningMarks(t *testing.T) {
	checkSlugs(t, Options{Unicode: true}, []slugCase{
		{"Cre\u0300me", "cre\u0300me"},
		{"\u0301abc", "abc"},
		{"a \u0301b", "a-b"},
	})
}

func TestVeryLongInput(t *testing.T) {
	long := strings.Repeat("Crème Brûlée ", 5000)
	s := Slugify(long)
	if !strings.HasPrefix(s, "creme-brulee-creme-brulee") {
		t.Errorf("Slugify(long) starts %q", s[:30])
	}
	if len(s) != 5000*13-1 {
		t.Errorf("len(Slugify(long)) = %d, want %d", len(s), 5000*13-1)
	}
	if got := SlugifyWith(long, Options{MaxLength: 30}); got != "creme-brulee-creme-brulee" {
		t.Errorf("capped = %q", got)
	}
}

func TestTransliterate(t *testing.T) {
	cases := []slugCase{
		{"Crème Brûlée & Co.", "Creme Brulee & Co."},
		{"Łódź", "Lodz"},
		{"Привет, мир!", "Privet, mir!"},
		{"Straße 東京", "Strasse "},
		{"Жук Ёж", "Zhuk Yozh"},
	}
	for _, c := range cases {
		if got := Transliterate(c.in); got != c.want {
			t.Errorf("Transliterate(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSeparator(t *testing.T) {
	if Hyphen.Text() != "-" || Hyphen.Byte() != '-' || Underscore.Text() != "_" || Underscore.Byte() != '_' {
		t.Error("separator characters")
	}
	if (Options{}).Separator != Hyphen {
		t.Error("the zero Options must use Hyphen")
	}
}
