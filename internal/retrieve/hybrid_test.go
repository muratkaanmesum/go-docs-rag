package retrieve

import "testing"

func TestRRF(t *testing.T) {
	r := func(id int64) Result { return Result{ID: id} }
	// 2 is second in both lists, so it beats 1 and 3, which each top only one list.
	got := RRF([]Result{r(1), r(2), r(4)}, []Result{r(3), r(2)})
	want := []int64{2, 1, 3, 4}
	if len(got) != len(want) {
		t.Fatalf("got %d results, want %d", len(got), len(want))
	}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("rank %d: got id %d, want %d", i, got[i].ID, id)
		}
	}
}
