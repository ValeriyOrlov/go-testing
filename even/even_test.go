package even

import "testing"

func TestIsEven(t *testing.T) {
	if got, want := IsEven(2), true; got != want {
		t.Errorf("got %t, want %t", got, want)
	}
	if got, want := IsEven(3), false; got != want {
		t.Errorf("got %t, want %t", got, want)
	}
	if got, want := IsEven(0), true; got != want {
		t.Errorf("got %t, want %t", got, want)
	}
	if got, want := IsEven(-4), true; got != want {
		t.Errorf("got %t, want %t", got, want)
	}
	if got, want := IsEven(-7), false; got != want {
		t.Errorf("got %t, want %t", got, want)
	}
}
