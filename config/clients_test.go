package config

import "testing"

type greeter interface{ Greet() string }

type impl struct{}

func (*impl) Greet() string { return "hi" }

func TestOptional(t *testing.T) {
	var nilPtr *impl
	if got := Optional[greeter](nilPtr); got != nil {
		t.Fatalf("nil pointer must become nil interface, got %#v", got)
	}
	if got := Optional[greeter](&impl{}); got == nil || got.Greet() != "hi" {
		t.Fatalf("non-nil pointer must pass through, got %#v", got)
	}
}
