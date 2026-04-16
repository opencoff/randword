// randword_test.go - Tests for pronounceable random word generation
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

package words

import (
	"fmt"
	"testing"
)

func TestGenWordlistSize(t *testing.T) {
	wl := GenWordlist(2, 9)
	if wl.Len() == 0 {
		t.Fatal("GenWordlist returned no words")
	}
	t.Logf("GenWordlist(2,9) has %d entries", wl.Len())

	for _, w := range wl {
		n := len(w)
		if n < 2 || n > 9 {
			t.Errorf("word %q has length %d, want 2..9", w, n)
		}
	}
}

func TestGenWordlistBounds(t *testing.T) {
	wl := GenWordlist(3, 3)
	for _, w := range wl {
		if len(w) != 3 {
			t.Errorf("word %q has length %d, want exactly 3", w, len(w))
		}
	}
	t.Logf("GenWordlist(3,3) has %d entries", wl.Len())

	wl = GenWordlist(4, 6)
	for _, w := range wl {
		n := len(w)
		if n < 4 || n > 6 {
			t.Errorf("word %q has length %d, want 4..6", w, n)
		}
	}
	t.Logf("GenWordlist(4,6) has %d entries", wl.Len())
}

func TestRandPhrase(t *testing.T) {
	wl := GenWordlist(3, 7)
	for _, nwords := range []int{2, 3, 4, 5} {
		pw := wl.RandPhrase(nwords, " ")
		if pw == "" {
			t.Errorf("RandPhrase(%d) returned empty", nwords)
		}
		t.Logf("CVC  %d words: %s", nwords, pw)
	}
}

func TestWordLength(t *testing.T) {
	wl := GenWordlist(3, 6)
	for _, n := range []int{3, 5, 7, 8, 10, 12, 15} {
		w := wl.Word(n)
		if len(w) != n {
			t.Errorf("Word(%d) = %q (len %d)", n, w, len(w))
		}
	}
}

func TestWordSamples(t *testing.T) {
	wl := GenWordlist(3, 6)

	fmt.Println("-- CVC multi-syllable words (Wordlist.Word) --")
	for _, n := range []int{5, 7, 9, 12} {
		fmt.Printf("  len=%2d:", n)
		for i := 0; i < 8; i++ {
			fmt.Printf("  %s", wl.Word(n))
		}
		fmt.Println()
	}

	fmt.Println("-- CVC multi-syllable phrases --")
	for i := 0; i < 10; i++ {
		fmt.Printf("  %s\n", wl.RandPhrase(3, "-"))
	}
}
