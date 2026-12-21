package calc

import "testing"

func TestTryExpressions(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"1 + 2 * 3", "7", true},
		{"(1+2)*3", "9", true},
		{"2^3^2", "512", true},
		{"-2^2", "-4", true},
		{"2^-3", "0.125", true},
		{"10%", "0.1", true},
		{"200 * 10%", "20", true},
		{"sqrt(9)", "3", true},
		{"sqrt(2)", "1.414213562", true},
		{"0.1 + 0.2", "0.3", true},
		{"1 / 3", "0.3333333333", true},
		{"1 / 0", "", false},
		{"2 +", "", false},
		{"foo", "", false},
		{"sin(0)", "0", true},
		{"pi", "3.141592654", true},
		{"round(2.6)", "3", true},
		{"floor(2.9)", "2", true},
		{"ceil(2.1)", "3", true},
		{"log(100)", "2", true},
		{"ln(1)", "0", true},
		{"abs(-5)", "5", true},
		{"3cm", "", false},
		{"", "", false},
		{"   ", "", false},
		{" 42 ", "42", true},
		{"2 + foo", "", false},
		{"1e3", "1000", true},
		{"(2+3", "", false},
		{"2)", "", false},
	}
	for _, tc := range cases {
		got, ok := Try(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("Try(%q) = %q, %v; want %q, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}
