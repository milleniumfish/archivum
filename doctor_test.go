package main

import "testing"

func TestRemoteConfigured(t *testing.T) {
	cases := []struct {
		name    string
		remotes []string
		remote  string
		want    bool
	}{
		{"found", []string{"protondrive:", "gdrive:"}, "protondrive", true},
		{"not found", []string{"gdrive:"}, "protondrive", false},
		{"empty list", []string{""}, "protondrive", false},
		{"whitespace tolerant", []string{"  protondrive: \n"}, "protondrive", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := remoteConfigured(c.remotes, c.remote); got != c.want {
				t.Errorf("remoteConfigured(%v, %q) = %v, want %v", c.remotes, c.remote, got, c.want)
			}
		})
	}
}
