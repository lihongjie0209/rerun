package run

import "testing"

func TestQuote(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in, want string
	}{
		{"nginx", "nginx"},
		{"", "''"},
		{"hello world", "'hello world'"},
		{"abc(')123", `'abc('"'"')123'`},
		{"a=b", "a=b"},
		{"*.local, 169.254/16", `'*.local, 169.254/16'`},
		{"abc(!)123", `'abc(!)123'`},
		{"(a -a) && (b -b)", `'(a -a) && (b -b)'`},
		{"label=level:s0:c100,c200", "'label=level:s0:c100,c200'"},
		{"device=0,1", "'device=0,1'"},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			t.Parallel()
			if got := quote(tt.in); got != tt.want {
				t.Fatalf("quote(%q)=%s, want %s", tt.in, got, tt.want)
			}
		})
	}
}
