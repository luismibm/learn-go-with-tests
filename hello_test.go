package playground

import "testing"

func TestHello(t *testing.T) {
	got := Hello()
	want := "Hi"

	if got != want {
		t.Errorf("not the same")
	}
}
