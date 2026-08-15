
package snap

import "testing"

func TestVersionRestored(t *testing.T) {
	s := New()
	s.Put("a", "1")
	s.Put("b", "2")
	data, ver := s.Snapshot()
	s2 := New()
	s2.Put("x", "9")
	s2.Restore(data, ver)
	if s2.Version() != ver {
		t.Fatalf("version=%d want %d", s2.Version(), ver)
	}
}
