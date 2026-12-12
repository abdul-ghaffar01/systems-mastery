package slicesx

import (
	"reflect"
	"testing"
)

func TestReverse(t *testing.T) {
	cases := [][]int{{}, {1}, {1, 2}, {1, 2, 3}, {1, 2, 3, 4}}
	want := [][]int{{}, {1}, {2, 1}, {3, 2, 1}, {4, 3, 2, 1}}
	for i, c := range cases {
		Reverse(c)
		if !reflect.DeepEqual(c, want[i]) {
			t.Errorf("Reverse case %d: got %v, want %v", i, c, want[i])
		}
	}
}

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		in   []string
		i    int
		want []string
	}{
		{[]string{"a"}, 0, []string{}},
		{[]string{"a", "b", "c"}, 0, []string{"b", "c"}},
		{[]string{"a", "b", "c"}, 1, []string{"a", "c"}},
		{[]string{"a", "b", "c"}, 2, []string{"a", "b"}},
	}
	for _, tt := range tests {
		got := RemoveAt(append([]string(nil), tt.in...), tt.i)
		if len(got) != len(tt.want) || (len(got) > 0 && !reflect.DeepEqual(got, tt.want)) {
			t.Errorf("RemoveAt(%v, %d) = %v, want %v", tt.in, tt.i, got, tt.want)
		}
	}
}

func TestFilterInPlace(t *testing.T) {
	s := []int{1, 2, 3, 4, 5, 6}
	got := FilterInPlace(s, func(n int) bool { return n%2 == 0 })
	if !reflect.DeepEqual(got, []int{2, 4, 6}) {
		t.Fatalf("got %v, want [2 4 6]", got)
	}
	if &got[0] != &s[0] {
		t.Error("result does not reuse the input's backing array")
	}

	allocs := testing.AllocsPerRun(100, func() {
		in := []int{1, 2, 3, 4, 5, 6}
		_ = FilterInPlace(in[:], func(n int) bool { return n > 3 })
	})
	if allocs > 0 {
		t.Errorf("FilterInPlace allocated %v times per run, want 0", allocs)
	}
}

func TestChunk(t *testing.T) {
	s := []int{1, 2, 3, 4, 5}
	got := Chunk(s, 2)
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Chunk = %v, want %v", got, want)
	}

	got[0] = append(got[0], 99)
	if got[1][0] != 3 || s[2] != 3 {
		t.Errorf("appending to chunk 0 overwrote data: chunk1=%v s=%v", got[1], s)
	}

	defer func() {
		if recover() == nil {
			t.Error("Chunk(s, 0) should panic")
		}
	}()
	Chunk(s, 0)
}
