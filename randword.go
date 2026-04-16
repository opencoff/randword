// randword.go - Pronounceable random word generation using CVC syllables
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

// Package words generates pronounceable random words and phrases
// using consonant-vowel-consonant (CVC) syllables. No dictionary is
// needed; words are constructed by combining initial consonants,
// vowels, and final consonants into syllables of a given length range.
//
// Basic usage:
//
//	wl := words.GenWordlist(3, 6) // syllables between 3 and 6 chars
//	word := wl.Word(8)           // one 8-char pronounceable word
//	phrase := wl.RandPhrase(4, "-") // four random syllables, dash-separated
package words

import (
	"math/rand/v2"
	"strings"
)

// Pronounceable word generation using consonant-vowel-consonant syllables.
// Ported from Hermann Schaaf's algorithm (no dictionary needed).

var (
	initialConsonants []string
	finalConsonants   []string
	syllableVowels    = []string{"a", "e", "i", "o", "u"}
)

func init() {
	// Single consonants minus vowels and confusable letters {q, x, c}
	initSingles := strings.Split("bdfghjklmnprstvwz", "")
	initClusters := []string{
		"bl", "br", "cl", "cr", "dr", "fl",
		"fr", "gl", "gr", "pl", "pr", "sk",
		"sl", "sm", "sn", "sp", "st", "str",
		"sw", "tr",
	}
	initialConsonants = append(initSingles, initClusters...)

	// Single consonants minus vowels and confusable {q, x, c, s, j}
	finalSingles := strings.Split("bdfghklmnprtvwz", "")
	finalClusters := []string{
		"ct", "ft", "mp", "nd", "ng", "nk",
		"nt", "pt", "sk", "sp", "ss", "st",
	}
	finalConsonants = append(finalSingles, finalClusters...)
}

// Wordlist is a list of pronounceable CVC syllables.
type Wordlist []string

// GenWordlist returns all pronounceable CVC syllables whose length
// is between minLen and maxLen inclusive.
func GenWordlist(minLen, maxLen int) Wordlist {
	if minLen < 2 {
		minLen = 2
	}
	var words Wordlist
	for _, ic := range initialConsonants {
		for _, v := range syllableVowels {
			for _, fc := range finalConsonants {
				w := ic + v + fc
				n := len(w)
				if n >= minLen && n <= maxLen {
					words = append(words, w)
				}
			}
		}
	}
	return words
}

// Pick returns a random word from the wordlist.
func (wl Wordlist) Pick() string {
	return wl[rand.IntN(len(wl))]
}

// Len returns the number of words in the wordlist.
func (wl Wordlist) Len() int {
	return len(wl)
}

// Word generates a pronounceable word of exactly n characters by
// concatenating CVC syllables. The last syllable is chosen to fit
// the remaining space exactly.
func (wl Wordlist) Word(n int) string {
	if n <= 0 {
		return ""
	}

	var buf strings.Builder
	buf.Grow(n)

	for buf.Len() < n {
		rem := n - buf.Len()

		// Find syllables that fit exactly in the remaining space
		fit := wl.ofLen(rem)
		if len(fit) > 0 {
			buf.WriteString(fit[rand.IntN(len(fit))])
			continue
		}

		// No exact fit; pick any syllable that's shorter than remaining
		short := wl.shorterThan(rem)
		if len(short) > 0 {
			buf.WriteString(short[rand.IntN(len(short))])
			continue
		}

		// Remaining space is too small for any syllable (1 char);
		// fill with a random vowel
		buf.WriteByte(syllableVowels[rand.IntN(len(syllableVowels))][0])
	}

	return buf.String()
}

// ofLen returns syllables whose length is exactly n.
func (wl Wordlist) ofLen(n int) []string {
	var out []string
	for _, w := range wl {
		if len(w) == n {
			out = append(out, w)
		}
	}
	return out
}

// shorterThan returns syllables whose length is less than n.
func (wl Wordlist) shorterThan(n int) []string {
	var out []string
	for _, w := range wl {
		if len(w) < n {
			out = append(out, w)
		}
	}
	return out
}

// RandPhrase generates a phrase of nwords, each produced by gen,
// joined by sep.
func (wl Wordlist) RandPhrase(nwords int, sep string) string {
	parts := make([]string, nwords)
	for i := range parts {
		parts[i] = wl.Pick()
	}
	return strings.Join(parts, sep)
}
