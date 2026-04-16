# randword

Generate pronounceable random words and phrases using
consonant-vowel-consonant (CVC) syllables. No dictionary needed.

## Library Usage

```go
import words "github.com/opencoff/randword"

// Generate a wordlist with syllables between 3 and 6 chars
wl := words.GenWordlist(3, 6)

// Generate a single 8-character pronounceable word
word := wl.Word(8)

// Pick a random syllable from the wordlist
syl := wl.Pick()

// Generate a phrase of 4 random syllables, dash-separated
phrase := wl.RandPhrase(4, "-")
```

## CLI

```bash
go install github.com/opencoff/randword/cmd/randword@latest
```

```
Usage: randword [options] [NWORDS]

Generate pronounceable random words.

NWORDS  Number of words to generate [1]

Options:
  -m, --min-word-len M   Pick words at least M chars in length (default 5)
  -M, --max-word-len N   Pick words at most N chars in length (default 8)
  -s, --separator C      Separate multiple words with separator C (default "-")
```

### Examples

```bash
# Single random word (5-8 chars)
$ randword
splink

# Four words, dash-separated
$ randword 4
crostua-slang-slonteu-strim

# Short words, dot-separated
$ randword -m 3 -M 5 -s "." 3
dov.snung.gomp
```

## License

Apache 2.0 — see [LICENSE](LICENSE) for details.
