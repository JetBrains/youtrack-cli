package internal

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
)

// at returns the UTF-16 offset of the first occurrence of fragment in text.
func at(t *testing.T, text, fragment string) TextAnchor {
	t.Helper()
	i := strings.Index(text, fragment)
	if i < 0 {
		t.Fatalf("%q not in %q", fragment, text)
	}
	start := len(utf16.Encode([]rune(text[:i])))
	return TextAnchor{ID: fragment, Start: start, End: start + len(utf16.Encode([]rune(fragment)))}
}

func TestReanchor(t *testing.T) {
	const base = "# Title\n\nalpha beta gamma\n\ndelta epsilon zeta\n\neta theta iota\n"
	tests := []struct {
		name      string
		old, new  string
		fragments []string
		wantMoved []string // fragments whose anchors must move to their position in new
		wantLost  []string
	}{
		{name: "identical text", old: base, new: base, fragments: []string{"beta"}},
		{
			name: "thread before the edit stays", old: base,
			new:       strings.Replace(base, "eta theta", "eta THETA", 1),
			fragments: []string{"beta", "epsilon"},
		},
		{
			name: "thread after the edit shifts", old: base,
			new:       strings.Replace(base, "# Title", "# A much longer title", 1),
			fragments: []string{"beta", "theta"}, wantMoved: []string{"beta", "theta"},
		},
		{
			name: "thread inside the edit is found by context", old: base,
			new:       strings.Replace(base, "delta epsilon zeta", "inserted words delta epsilon and more", 1),
			fragments: []string{"epsilon"}, wantMoved: []string{"epsilon"},
		},
		{
			name: "rewritten fragment is lost", old: base,
			new:       strings.Replace(base, "delta epsilon zeta", "something else", 1),
			fragments: []string{"epsilon", "theta"}, wantMoved: []string{"theta"}, wantLost: []string{"epsilon"},
		},
		{
			name: "ambiguous fragment without context is lost",
			old:  "one x two\n", new: "x x x\n",
			fragments: []string{"x"}, wantLost: []string{"x"},
		},
		{
			name: "offsets count UTF-16 code units", old: "привет 😀 мир\nконец\n",
			new:       "😀😀 привет 😀 мир\nконец\n",
			fragments: []string{"мир", "конец"}, wantMoved: []string{"мир", "конец"},
		},
		{
			name:      "rewritten fragment is not moved onto a copy in unchanged text",
			old:       "See Foo here.\n\nThe thread is on Foo in this sentence.\n",
			new:       "See Foo here.\n\nThe sentence was rewritten.\n",
			fragments: []string{"on Foo"}, wantLost: []string{"on Foo"},
		},
		{
			name: "edit splitting a surrogate pair shifts nothing",
			old:  "a😀b tail\n", new: "a😃b tail\n",
			fragments: []string{"tail"},
		},
		{
			name:      "short fragment is not moved into an unrelated word",
			old:       "We use Go.\n\nIt is fast.\n",
			new:       "We use Go.\n\nThis was rewritten.\n",
			fragments: []string{"is"}, wantLost: []string{"is"},
		},
		{
			name:      "short fragment is not moved into a rewritten sentence",
			old:       "Intro.\n\nThe API key must be rotated monthly.\n",
			new:       "Intro.\n\nNever share a key with anyone.\n",
			fragments: []string{"key"}, wantLost: []string{"key"},
		},
		{
			name:      "fragment whose neighboring words survive is found",
			old:       "Intro.\n\nWe moved fast, then the deadline slipped twice.\n",
			new:       "Intro.\n\nOur team shipped. The deadline slipped once.\n",
			fragments: []string{"deadline"}, wantMoved: []string{"deadline"},
		},
		{
			name:      "long fragment is found when the words around it changed",
			old:       "Intro.\n\ngamma\n\ndelta epsilon zeta\n",
			new:       "Intro.\n\ngamma\n\nnew words before delta epsilon, and zeta is gone\n",
			fragments: []string{"delta epsilon"}, wantMoved: []string{"delta epsilon"},
		},
		{
			name:      "long fragment is not moved into the middle of a word",
			old:       "Intro.\n\nWe met at the conference room.\n",
			new:       "Intro.\n\nThe preconference roomy talks.\n",
			fragments: []string{"conference room"}, wantLost: []string{"conference room"},
		},
		{
			name:      "fragment in backticks is not moved into a longer word",
			old:       "Intro.\n\nSet the `id` field first.\n",
			new:       "Intro.\n\nUse an `identifier` column instead.\n",
			fragments: []string{"id"}, wantLost: []string{"id"},
		},
		{
			name:      "fragment in quotes is not moved into a longer word",
			old:       "Intro.\n\nthe \"art\" of it\n",
			new:       "Intro.\n\nan \"article\" about it\n",
			fragments: []string{"art"}, wantLost: []string{"art"},
		},
		{
			name:      "copy in unchanged text does not stop the search",
			old:       "Step 2: run the install command later on.\n\nStep 1: run the install command now.\n",
			new:       "Step 2: run your install command later today.\n\nStep 1: run the install command now.\n",
			fragments: []string{"install command"}, wantMoved: []string{"install command"},
		},
		{
			name:      "nine-unit fragment is not matched without context",
			old:       "Intro.\n\nold ninechars old\n",
			new:       "Intro.\n\nnew ninechars new\n",
			fragments: []string{"ninechars"}, wantLost: []string{"ninechars"},
		},
		{
			name:      "ten-unit fragment is matched without context",
			old:       "Intro.\n\nold tenletters old\n",
			new:       "Intro.\n\nnew new tenletters new\n",
			fragments: []string{"tenletters"}, wantMoved: []string{"tenletters"},
		},
		{
			name:      "long fragment is not moved where one edge joins a word",
			old:       "Intro.\n\nold tenletters old\n",
			new:       "Intro.\n\nnew tenlettersmith new\n",
			fragments: []string{"tenletters"}, wantLost: []string{"tenletters"},
		},
		{
			name: "fragment at the end keeps the document boundary as context",
			old:  "one two three beta", new: "four beta five",
			fragments: []string{"beta"}, wantLost: []string{"beta"},
		},
		{
			name:      "emoji next to a fragment counts as context",
			old:       "Intro.\n\n😀 beta 😃 old\n",
			new:       "Intro.\n\nnew 😀 beta 😃 new\n",
			fragments: []string{"beta"}, wantMoved: []string{"beta"},
		},
		{
			name: "fragment at the start keeps the document boundary as context",
			old:  "beta one two three\n", new: "alpha beta four\n",
			fragments: []string{"beta"}, wantLost: []string{"beta"},
		},
		{
			name: "truncated text keeps the head and loses the rest",
			old:  "abc def ghi", new: "abc",
			fragments: []string{"abc", "c d", "ghi"}, wantLost: []string{"c d", "ghi"},
		},
		{
			name: "deletion inside a fragment that survives moves it",
			old:  "x aab y", new: "x ab y",
			fragments: []string{"ab y"}, wantMoved: []string{"ab y"},
		},
		{
			name: "fragment straddling the edit boundary is lost",
			old:  "hello world end", new: "hello world, big end",
			fragments: []string{"world end"}, wantLost: []string{"world end"},
		},
		{
			name: "emptied text loses every thread",
			old:  "alpha beta", new: "",
			fragments: []string{"alpha", "beta"}, wantLost: []string{"alpha", "beta"},
		},
		{
			name: "moved paragraph keeps its threads", old: base,
			new:       "# Title\n\neta theta iota\n\nalpha beta gamma\n\ndelta epsilon zeta\n",
			fragments: []string{"theta", "beta"}, wantMoved: []string{"theta", "beta"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var anchors []TextAnchor
			for _, f := range tt.fragments {
				anchors = append(anchors, at(t, tt.old, f))
			}
			moved, lost := Reanchor(tt.old, tt.new, anchors)

			wantMoved := map[string]TextAnchor{}
			for _, f := range tt.wantMoved {
				wantMoved[f] = at(t, tt.new, f)
			}
			if len(moved) != len(wantMoved) {
				t.Fatalf("moved = %v, want %v", moved, tt.wantMoved)
			}
			for _, m := range moved {
				if want, ok := wantMoved[m.ID]; !ok || want != m {
					t.Errorf("moved %v, want %v", m, want)
				}
			}
			if len(lost) != len(tt.wantLost) {
				t.Fatalf("lost = %v, want %v", lost, tt.wantLost)
			}
			for i, l := range lost {
				if l != at(t, tt.old, tt.wantLost[i]) {
					t.Errorf("lost %v must keep its old offsets", l)
				}
			}
		})
	}
}

func TestReanchorInvalidOffsets(t *testing.T) {
	anchors := []TextAnchor{{ID: "neg", Start: -1, End: -1}, {ID: "past", Start: 2, End: 99}, {ID: "rev", Start: 3, End: 1}}
	moved, lost := Reanchor("abcdef", "abcdefg", anchors)
	if len(moved) != 0 {
		t.Fatalf("moved = %v; invalid anchors must not move", moved)
	}
	if !slices.Equal(lost, anchors) {
		t.Fatalf("lost = %v, want %v unchanged", lost, anchors)
	}
}

func TestReanchorEmptyAnchor(t *testing.T) {
	anchors := []TextAnchor{{ID: "inside", Start: 8, End: 8}, {ID: "before", Start: 2, End: 2}}
	moved, lost := Reanchor("alpha beta gamma", "alpha BETA gamma", anchors)
	if len(moved) != 0 || !slices.Equal(lost, anchors[:1]) {
		t.Fatalf("moved = %v, lost = %v; an empty anchor in the edit is lost, one before it stays", moved, lost)
	}
}
