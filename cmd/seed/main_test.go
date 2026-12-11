package main

import "testing"

func TestCheckSeedAllowed(t *testing.T) {
	cases := []struct {
		env, allow string
		ok         bool
	}{
		{"production", "", false},
		{"Production", "false", false},
		{"production", "true", true},
		{"development", "", true},
		{"", "", true},
	}
	for _, c := range cases {
		if err := checkSeedAllowed(c.env, c.allow); (err == nil) != c.ok {
			t.Errorf("env=%q allow=%q: got err=%v", c.env, c.allow, err)
		}
	}
}
