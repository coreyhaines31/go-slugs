#!/bin/sh
# CLI smoke test: builds cmd/slug and checks stdout and exit codes on the
# cases from the blood-slugs CI smoke test. Run from the repository root.
set -eu

bin=$(mktemp -d)/slug
trap 'rm -rf "$(dirname "$bin")"' EXIT
go build -o "$bin" ./cmd/slug

expect() {
  want_out=$1; want_code=$2; shift 2
  set +e
  got_out=$("$bin" "$@" 2>/dev/null)
  got_code=$?
  set -e
  if [ "$got_out" != "$want_out" ] || [ "$got_code" != "$want_code" ]; then
    echo "FAIL: slug $*"
    echo "  want ($want_code): $want_out"
    echo "  got  ($got_code): $got_out"
    exit 1
  fi
  echo "ok: slug $* -> $got_out ($got_code)"
}

expect "creme-brulee-co" 0 "Crème Brûlée & Co."
expect "hello_world" 0 --separator _ "Hello, World!"
expect "a-very-long-article" 0 --max-length 20 "A very long article title here"
expect "привет-мир" 0 --unicode "Привет мир"
expect "privet-mir" 0 "Привет мир"
expect '{"input":"Hello, World!","slug":"hello-world"}' 0 --json "Hello, World!"
expect "" 1 "!!!"
expect "" 2
expect "" 2 --separator x hi
expect "" 2 --max-length abc hi
expect "" 2 --no-such-flag hi
"$bin" --help | grep -q "Usage: slug"
echo "ok: slug --help"
test "$(printf 'One Title\nŁódź\n' | "$bin" --stdin)" = "$(printf 'one-title\nlodz')"
echo "ok: slug --stdin"
echo "smoke test passed"
