package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestMeasurePreviewLines(t *testing.T) {
	got := measurePreviewLines([]string{"abc", "é東京", ""})
	want := []int{3, 5, 0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestClipLine(t *testing.T) {
	for _, tc := range []struct {
		offset, width int
		want          string
	}{
		{0, 4, "é東"},
		{1, 4, "東京"},
		{2, 4, " 京!"},
		{3, 4, "京!"},
		{6, 4, ""},
	} {
		if got := clipLine("é東京!", tc.offset, tc.width); got != tc.want {
			t.Errorf("offset %d, width %d: got %q, want %q", tc.offset, tc.width, got, tc.want)
		}
	}
}

func TestBoundedPreviewOffset(t *testing.T) {
	for _, tc := range []struct {
		name                                string
		lines                               []int
		requested, top, width, height, want int
	}{
		{"no scroll when content fits", []int{3, 5}, 8, 0, 10, 2, 0},
		{"ordinary scroll", []int{40}, 8, 0, 10, 1, 8},
		{"right boundary", []int{40}, 200, 0, 10, 1, 30},
		{"left boundary", []int{40}, -8, 0, 10, 1, 0},
		{"exact fit", []int{10}, 8, 0, 10, 1, 0},
		{"ignore offscreen long lines", []int{4, 8, 400}, 100, 0, 20, 2, 0},
		{"limit from visible long line", []int{4, 40, 400}, 100, 0, 10, 2, 30},
		{"vertical origin", []int{400, 40, 4}, 100, 1, 10, 2, 30},
		{"wider viewport clamps offset", []int{40}, 30, 0, 35, 1, 5},
		{"empty content", nil, 8, 0, 10, 2, 0},
		{"zero width", []int{40}, 8, 0, 0, 1, 0},
		{"zero height", []int{40}, 8, 0, 10, 0, 0},
		{"invalid top", []int{40}, 8, 2, 10, 1, 0},
		{"negative top", []int{40}, 8, -1, 10, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := boundedPreviewOffset(tc.lines, tc.requested, tc.top, tc.width, tc.height); got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRepeatedScrollStopsAtLastVisibleContent(t *testing.T) {
	line := strings.Repeat("東京", 20) + "x!!"
	widths := measurePreviewLines([]string{line})
	offset := 0
	for i := 0; i < 100; i++ {
		offset = boundedPreviewOffset(widths, offset+8, 0, 20, 1)
	}
	if offset != 63 {
		t.Fatalf("rightmost offset = %d, want 63", offset)
	}
	if got := clipLine(line, offset, 20); !strings.HasSuffix(got, "x!!") {
		t.Fatalf("rightmost preview lost suffix: %q", got)
	}
	for i := 0; i < 100; i++ {
		offset = boundedPreviewOffset(widths, offset-8, 0, 20, 1)
	}
	if offset != 0 {
		t.Fatalf("leftmost offset = %d, want 0", offset)
	}
}
