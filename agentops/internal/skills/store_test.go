package skills

import "testing"

func TestRejectTraversal(t *testing.T) {
	s := New(".")
	if _, err := s.Load("../secret"); err == nil {
		t.Fatal("expected traversal rejection")
	}
}
