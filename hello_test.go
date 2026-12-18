package playground

import "testing"

const name = "Luismi"

func TestHello(t *testing.T) {
	t.Run("saying hello to someone specific", func(t *testing.T) {
		got := Hello("Luismi", "EN")
		want := "Hello, Luismi"
		assertCorrectMessage(t, got, want)
	})
	t.Run("saying hello when empty string supplied", func(t *testing.T) {
		got := Hello("", "EN")
		want := "Hello, anon"
		assertCorrectMessage(t, got, want)
	})
	t.Run("spanish variant", func(t *testing.T) {
		got := Hello("Luismi", "ES")
		want := "Hola, Luismi"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got string, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
