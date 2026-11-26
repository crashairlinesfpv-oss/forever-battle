package update

import "testing"

func TestNewer(t *testing.T) {
	cases := []struct {
		remote, local string
		want          bool
	}{
		{"0.2.0", "0.1.0", true},
		{"0.1.0", "0.1.0", false},
		{"0.1.0", "0.1.1", false},
		{"1.0", "0.9.9", true},
		{"v0.3.0", "0.2.1", true},
	}
	for _, tc := range cases {
		if got := Newer(tc.remote, tc.local); got != tc.want {
			t.Fatalf("Newer(%s, %s) = %v", tc.remote, tc.local, got)
		}
	}
}
