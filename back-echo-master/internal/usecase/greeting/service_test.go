package greeting

import "testing"

func TestGreet(t *testing.T) {
	service := NewService()

	got := service.Greet("template")
	if got != "Hello, template!" {
		t.Fatalf("unexpected greeting: %s", got)
	}
}
