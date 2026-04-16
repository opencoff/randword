// main.go - CLI for generating pronounceable random words
//
// (c) 2025, 2026 Sudhi Herle <sw-at-herle.net>
//
// License: Apache 2.0
// SPDX-License-Identifier: Apache-2.0
//
// If you need a commercial license for this work, please contact
// the author.
//
// This software does not come with any express or implied
// warranty; it is provided "as is". No claim  is made to its
// suitability for any purpose.

package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	flag "github.com/opencoff/pflag"
	words "github.com/opencoff/randword"
)

func main() {
	var minLen, maxLen int
	var sep string

	flag.IntVarP(&minLen, "min-word-len", "m", 5, "Pick words at least `M` chars in length")
	flag.IntVarP(&maxLen, "max-word-len", "M", 8, "Pick words at most `N` chars in length")
	flag.StringVarP(&sep, "separator", "s", "-", "Separate multiple words with separator `C`")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] [NWORDS]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Generate pronounceable random words.\n\n")
		fmt.Fprintf(os.Stderr, "NWORDS  Number of words to generate [1]\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if minLen < 2 {
		die("min-word-len must be >= 2")
	}
	if maxLen < minLen {
		die("max-word-len (%d) must be >= min-word-len (%d)", maxLen, minLen)
	}

	nwords := 1
	if flag.NArg() > 0 {
		n, err := strconv.Atoi(flag.Arg(0))
		if err != nil || n < 1 {
			die("invalid NWORDS: %s", flag.Arg(0))
		}
		nwords = n
	}

	wl := words.GenWordlist(2, 6)

	parts := make([]string, nwords)
	for i := range parts {
		n := minLen
		if maxLen > minLen {
			n += rand.IntN(maxLen - minLen + 1)
		}
		parts[i] = wl.Word(n)
	}
	fmt.Println(strings.Join(parts, sep))
}

func die(f string, args ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", args...)
	os.Exit(1)
}
