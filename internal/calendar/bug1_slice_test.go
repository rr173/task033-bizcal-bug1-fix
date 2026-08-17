package calendar

import "testing"

func TestBug1ValidEmptyRangeReturnsNonNilSlice(t *testing.T) {
	c, err := New(Config{Timezone: "Asia/Shanghai", Weekend: []int{6, 0}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	from, _ := ParseDate("2026-08-15")
	to, _ := ParseDate("2026-08-17")
	days := c.ListBusinessDays(from, to)
	if days == nil {
		t.Fatal("valid interval with no business days must return a non-nil empty slice")
	}
	if len(days) != 0 {
		t.Fatalf("got %v, want empty slice", days)
	}
}
