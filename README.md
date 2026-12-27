# go-slugs

A Go library and a small CLI that turn a title into a URL slug, including accented Latin letters and non-Latin scripts.

This is the Go version of [blood-slugs](https://github.com/coreyhaines31/blood-slugs), with the same behavior, tables, CLI options and exit codes. There is also a Rust version, [rust-slugs](https://github.com/coreyhaines31/rust-slugs).

```text
"Crème Brûlée & Co."  ->  creme-brulee-co
"Привет мир"          ->  privet-mir   (or привет-мир with --unicode)
"Straße" / "Łódź"     ->  strasse / lodz
```

It lowercases, trims, turns whitespace and punctuation into one separator, collapses repeats, strips separators from both ends, and spells Latin, Cyrillic and Greek letters in ASCII. It runs entirely offline: no network calls, no accounts, no analytics.

## Build

You need Go 1.24 or newer. There are no other dependencies: the library and CLI use only the Go standard library.

```sh
git clone https://github.com/coreyhaines31/go-slugs.git
cd go-slugs
go test ./...
go build -o slug ./cmd/slug
./slug "Hello, World!"
```

Or install the CLI with `go install github.com/coreyhaines31/go-slugs/cmd/slug@latest`.

The repository has two packages:

- `slugs/` is the library (`github.com/coreyhaines31/go-slugs/slugs`).
- `cmd/slug/` is the `slug` command.

`sh tools/smoke.sh` builds the CLI and runs the smoke test that CI runs.

## Use the library

```sh
go get github.com/coreyhaines31/go-slugs
```

```go
package main

import (
	"fmt"

	"github.com/coreyhaines31/go-slugs/slugs"
)

func main() {
	fmt.Println(slugs.Slugify("Crème Brûlée & Co.")) // creme-brulee-co
	fmt.Println(slugs.Slugify("Ærø"))                // aero
	fmt.Println(slugs.Slugify("Straße"))             // strasse
	fmt.Println(slugs.Slugify("Łódź"))               // lodz
	fmt.Println(slugs.Slugify("Привет мир"))         // privet-mir
	fmt.Println(slugs.Slugify("Καλημέρα κόσμε"))     // kalimera-kosme

	o := slugs.Options{Separator: slugs.Underscore, MaxLength: 20}
	fmt.Println(slugs.SlugifyWith("A very long article title here", o))          // a_very_long_article
	fmt.Println(slugs.SlugifyWith("Привет мир", slugs.Options{Unicode: true}))   // привет-мир
	fmt.Println(slugs.SlugifyWith("Hello World", slugs.Options{KeepCase: true})) // Hello-World

	fmt.Println(slugs.Transliterate("Crème Brûlée & Co.")) // Creme Brulee & Co.
}
```

The API:

| Item | What it does |
|---|---|
| `slugs.Slugify(text string) string` | The slug with default options: lowercase ASCII, hyphens, no length limit. |
| `slugs.SlugifyWith(text string, options slugs.Options) string` | The slug built with `options`. |
| `slugs.Options` | `Separator Separator` (zero value `Hyphen`), `MaxLength uint64` (`0`, the default, means no limit), `KeepCase bool`, `Unicode bool`. The zero value gives the defaults. |
| `slugs.Separator` | `slugs.Hyphen` (`-`) or `slugs.Underscore` (`_`); `.Text()` and `.Byte()` give the character. |
| `slugs.Transliterate(text string) string` | `text` with covered letters spelled in ASCII, keeping case, spacing and ASCII punctuation; other non-ASCII characters are dropped. |
| `slugs.ASCIISpelling(c, prev rune) (string, bool)` | The ASCII spelling of one lowercase code point, for callers building their own rules; `false` when no table covers it. |

None of these fail or panic: empty input, punctuation-only input, emoji and very long input all return a string, which is empty when the input has no letters or digits. Bytes that are not valid UTF-8 count as U+FFFD, which ends a word. The functions are safe to call from several goroutines at once.

## Use the CLI

```sh
$ slug "Crème Brûlée & Co."
creme-brulee-co
$ slug --separator _ "Hello, World!"
hello_world
$ slug --max-length 20 "A very long article title here"
a-very-long-article
$ slug --unicode "Привет мир"
привет-мир
$ slug --keep-case "Crème Brûlée & Co."
Creme-Brulee-Co
$ slug --json "Crème Brûlée & Co."
{"input":"Crème Brûlée & Co.","slug":"creme-brulee-co"}
$ printf 'Hello World\nŁódź\n' | slug --stdin
hello-world
lodz
```

Options (`slug --help` prints them):

| Option | Meaning |
|---|---|
| `-s, --separator SEP` | `-` (default) or `_`; `hyphen` and `underscore` also work. |
| `-m, --max-length N` | Longest slug in characters, cut at a word boundary; `0` (default) means no limit. |
| `-k, --keep-case` | Keep upper-case letters. |
| `-u, --unicode` | Keep letters of every script as Unicode instead of transliterating. |
| `--stdin` | Read one title per line from standard input; blank lines are skipped. |
| `--json` | Print `{"input":…,"slug":…}` per input (one object per line with `--stdin`); an empty slug adds `"error":"no letters or digits"`. |
| `-h, --help` / `-V, --version` | Print help or the version. |

Several `TEXT` arguments are joined with spaces, so `slug Hello World` prints `hello-world`. Put `--` before a title that starts with `-`.

Exit status: `0` when every input made a slug, `1` when a slug is empty (the input had no letters or digits) or output failed, and `2` for bad usage: an unknown flag, a separator other than `-` or `_`, a max length that is not a non-negative number, missing `TEXT`, or both `TEXT` and `--stdin`.

## How text becomes a slug

Each character is one of four kinds:

- **Letters and digits** are kept: ASCII as is, other letters spelled in ASCII from the tables below (or kept as Unicode with `--unicode`). Lowercased unless keep case is set.
- **Silent characters** vanish without splitting a word: the apostrophes `'`, `’` and `ʼ`, the soft hyphen, zero-width spaces and joiners, and emoji variation selectors. So `Don't Stop` gives `dont-stop`.
- **Combining marks** (decomposed accents such as U+0301) are dropped in ASCII mode, so decomposed `e` + `◌́` gives `e`. In Unicode mode they stay attached to the letter before them.
- **Everything else ends a word**: whitespace, ASCII and Unicode punctuation, symbols, emoji, and letters with no ASCII spelling. A run of these becomes one separator, and none appear at either end.

The maximum length counts characters (Unicode scalar values). The slug is cut at the last separator that fits, or mid-word when the first word alone is longer than the limit, and never ends in a separator.

### Scripts that are transliterated

| Script | Coverage | Examples |
|---|---|---|
| Latin | Latin-1 Supplement, Latin Extended-A, common Latin Extended-B letters (Romanian, Pinyin tones, Croatian digraphs), African and Azerbaijani letters, Latin Extended Additional including Vietnamese | `é`→`e`, `ü`→`u`, `ß`/`ẞ`→`ss`, `æ`→`ae`, `œ`→`oe`, `ø`→`o`, `ł`→`l`, `đ`/`ð`→`d`, `þ`→`th`, `ĳ`→`ij`, `ŋ`→`ng`, `ș`→`s`, `ə`→`e`, `ế`→`e` |
| Cyrillic | Russian, Ukrainian, Belarusian, Bulgarian, Serbian, Macedonian and Kazakh letters, with one Russian-based table | `ж`→`zh`, `х`→`kh`, `ц`→`ts`, `щ`→`shch`, `ю`→`yu`, `я`→`ya`, `ё`→`yo`, `є`→`ye`, `ї`→`yi`, `љ`→`lj`, `ъ` and `ь`→nothing |
| Greek | Modern monotonic Greek and polytonic Greek (Greek Extended), after a simplified ELOT 743 | `θ`→`th`, `χ`→`ch`, `ψ`→`ps`, `η`→`i`, `ου`→`ou`, `αυ`/`ευ`/`ηυ`→`av`/`ev`/`iv` |
| Digits | Arabic-Indic, Extended Arabic-Indic (Persian), Devanagari and fullwidth digits | `٢٠٢٦`→`2026` |
| Fullwidth Latin | Fullwidth A–Z and a–z | `ＡＢＣ`→`abc` |

A few letter-like Latin-1 signs are spelled too: `ª`→`a`, `º`→`o`, `µ`→`u`, `¹²³`→`123`.

### Scripts that are kept or dropped

Every other script has no ASCII table in v1: CJK (Han, Hiragana, Katakana), Hangul, Arabic and Persian letters, Hebrew, Devanagari and other Indic scripts, Thai, Armenian, Georgian, Ethiopic and the rest. In the default ASCII mode their letters end the word like punctuation, so `Tokyo 東京 Tower` gives `tokyo-tower` and `東京タワー` gives an empty slug (the CLI exits `1`). With `--unicode` (`Unicode: true`) they are kept, so `東京タワー 2026` gives `東京タワー-2026`.

Unicode mode keeps every letter and digit as Unicode, including accented Latin, Cyrillic and Greek: `Crème Brûlée` gives `crème-brûlée`. It lowercases with Unicode simple case mapping unless keep case is set.

## Limits of v1

- One Cyrillic table serves every language, so Ukrainian `и` gives `i` (not `y`) and Bulgarian `щ` gives `shch` (not `sht`): `Київ` gives `kiyiv`.
- Umlauts and rings take their base letter (`ä`→`a`, `ö`→`o`, `å`→`a`), not German or Scandinavian digraphs such as `ae`.
- Greek follows simplified ELOT 743: `αυ` and `ευ` always give `av` and `ev`, and `μπ` and `ντ` are not special.
- With keep case, a multi-letter spelling capitalizes its first letter only: `Ж` gives `Zh` and `Æ` gives `Ae`.
- There is no Unicode normalization. ASCII mode handles precomposed and decomposed accents alike, but Unicode mode keeps whichever form the input used.
- The length limit counts Unicode scalars, not bytes or grapheme clusters; a mid-word cut in Unicode mode can separate a letter from a combining mark that follows it.
- `&` is not spelled `and`; there are no stop words, no per-language rules and no duplicate-slug suffixes.
- Separators are `-` or `_` only.
- Case mapping and letter classes come from the Unicode tables of the Go release that builds the code (Unicode 15.0.0 in Go 1.24). In Unicode mode, letters added in later Unicode versions end a word instead of being kept.

## Data source and license

The transliteration tables in [`slugs/translit.go`](slugs/translit.go) come from blood-slugs, where they were written from the Unicode code charts, and are covered by this project's MIT license; they copy no third-party table or ISO standard text. The Latin base letters were cross-checked against Unicode canonical decompositions. Case mapping and letter classes come at runtime from the Go standard library's `unicode` package (BSD-3-Clause); no Unicode data files are bundled here. [`slugs/NOTICE`](slugs/NOTICE) records the same.

[`slugs/testdata/ascii_spelling.tsv`](slugs/testdata/ascii_spelling.tsv) lists the spelling of every code point the tables cover, generated by the blood-slugs reference, and the tests check the Go tables against every record.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
- [go-test-data](https://github.com/coreyhaines31/go-test-data): generates fake names, emails, addresses, and dates from a seed

## License

MIT. Copyright (c) 2026 Corey Haines. See [LICENSE](LICENSE).
