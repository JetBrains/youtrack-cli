package internal

import (
	"slices"
	"unicode"
	"unicode/utf16"
)

// reanchorContext is how many UTF-16 code units around a fragment help to find it again after an edit.
const reanchorContext = 30

// TextAnchor is a range of a text, in UTF-16 code units, as YouTrack stores inline thread offsets.
type TextAnchor struct {
	ID    string
	Start int
	End   int
}

// Reanchor maps anchors from oldText onto newText.
// Anchors before the changed region keep their offsets, anchors after it shift by the length difference,
// and anchors that touch it are found again by their fragment and its surrounding context.
// moved lists the anchors whose offsets changed, with the new offsets.
// lost lists the anchors that could not be found, with their old offsets; callers should leave them where they are.
func Reanchor(oldText, newText string, anchors []TextAnchor) (moved, lost []TextAnchor) {
	if oldText == newText {
		return nil, nil
	}
	old, cur := utf16.Encode([]rune(oldText)), utf16.Encode([]rune(newText))
	prefix := commonPrefix(old, cur)
	suffix := commonSuffix(old[prefix:], cur[prefix:])
	changedEnd := len(old) - suffix
	changed := [2]int{prefix, len(cur) - suffix}
	delta := len(cur) - len(old)
	for _, a := range anchors {
		switch {
		case a.Start < 0 || a.End < a.Start || a.End > len(old):
			lost = append(lost, a)
		case a.End <= prefix:
			// Entirely in the unchanged text before the edit.
		case a.Start >= changedEnd:
			if delta != 0 {
				moved = append(moved, TextAnchor{ID: a.ID, Start: a.Start + delta, End: a.End + delta})
			}
		default:
			start := findFragment(old, cur, a.Start, a.End, changed)
			if start < 0 {
				lost = append(lost, a)
			} else if start != a.Start {
				moved = append(moved, TextAnchor{ID: a.ID, Start: start, End: start + a.End - a.Start})
			}
		}
	}
	return moved, lost
}

// findFragment returns where old[start:end] is in cur, judged by its context, or -1 when it is missing or ambiguous.
// It tries the wide context, then the neighboring words, on both sides and then on one side.
// A one-sided context without a letter, digit or document edge, such as a backtick, is skipped:
// it would match "`id" inside "`identifier".
// Only a long fragment is matched without context, and only where its edges fall on the same kind of character
// as before: a short one would land on an unrelated occurrence, such as "is" inside "This".
// The match must overlap the changed region of cur: a copy in the unchanged text is a different occurrence,
// so the search goes on with the next probe.
func findFragment(old, cur []uint16, start, end int, changed [2]int) int {
	if start == end {
		return -1
	}
	// Bounding both texts with a sentinel makes the document start and end part of the context.
	old, cur = bounded(old), bounded(cur)
	start, end = start+1, end+1
	fragment := old[start:end]
	wide := [2][]uint16{old[max(0, start-reanchorContext):start], old[end:min(len(old), end+reanchorContext)]}
	word := [2][]uint16{old[wordBefore(old, start):start], old[end:wordAfter(old, end)]}
	inChanged := func(at int) bool { return at-1 < changed[1] && at-1+len(fragment) > changed[0] }
	for _, ctx := range [][2][]uint16{wide, word} {
		for _, probe := range [][2][]uint16{ctx, {ctx[0], nil}, {nil, ctx[1]}} {
			oneSided := probe[0] == nil || probe[1] == nil
			if oneSided && !slices.ContainsFunc(slices.Concat(probe[0], probe[1]), anchors) {
				continue
			}
			i := uniqueIndex(cur, slices.Concat(probe[0], fragment, probe[1]))
			if i < 0 {
				continue
			}
			if at := i + len(probe[0]); inChanged(at) {
				return at - 1
			}
		}
	}
	if len(fragment) < minBareFragment {
		return -1
	}
	at := uniqueIndex(cur, fragment)
	if at < 0 || !inChanged(at) || !sameEdges(old, start, end, cur, at, at+len(fragment)) {
		return -1
	}
	return at - 1
}

// minBareFragment is the shortest fragment, in UTF-16 code units, that is matched without any context.
const minBareFragment = 10

// sameEdges reports whether a[aStart:aEnd] and b[bStart:bEnd] are bounded by the same kind of character,
// a letter or digit or not, on each side; both texts are bounded, so the neighbors always exist.
func sameEdges(a []uint16, aStart, aEnd int, b []uint16, bStart, bEnd int) bool {
	return isWordChar(a[aStart-1]) == isWordChar(b[bStart-1]) && isWordChar(a[aEnd]) == isWordChar(b[bEnd])
}

// anchors reports whether u can pin a fragment down as one-sided context: a letter, a digit or a document edge.
func anchors(u uint16) bool {
	return u == boundary || isWordChar(u)
}

func isWordChar(u uint16) bool {
	r := rune(u)
	return !utf16.IsSurrogate(r) && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

// boundary is a noncharacter that is not expected in article text; it marks the start and end of a text.
const boundary = 0xFFFF

func bounded(text []uint16) []uint16 {
	return slices.Concat([]uint16{boundary}, text, []uint16{boundary})
}

// wordBefore returns where the word preceding text[i] starts, with the spaces between them;
// when text[i] is inside a word, it returns where that word starts.
func wordBefore(text []uint16, i int) int {
	for i > 0 && isSpace(text[i-1]) {
		i--
	}
	for i > 0 && !isSpace(text[i-1]) {
		i--
	}
	return i
}

// wordAfter returns where the word following text[i-1] ends, with the spaces between them;
// when text[i-1] is inside a word, it returns where that word ends.
func wordAfter(text []uint16, i int) int {
	for i < len(text) && isSpace(text[i]) {
		i++
	}
	for i < len(text) && !isSpace(text[i]) {
		i++
	}
	return i
}

func isSpace(u uint16) bool {
	return !utf16.IsSurrogate(rune(u)) && unicode.IsSpace(rune(u))
}

func commonPrefix(a, b []uint16) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

func commonSuffix(a, b []uint16) int {
	n := 0
	for n < len(a) && n < len(b) && a[len(a)-1-n] == b[len(b)-1-n] {
		n++
	}
	return n
}

// uniqueIndex returns the index of the only occurrence of needle in haystack, or -1 when there is none or more than one.
func uniqueIndex(haystack, needle []uint16) int {
	found := -1
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if !slices.Equal(haystack[i:i+len(needle)], needle) {
			continue
		}
		if found >= 0 {
			return -1
		}
		found = i
	}
	return found
}
