package pinp

import "testing"

func TestShellQuote(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "''"},
		{"podman", "podman"},
		{"a-b_c.d/e:f,g+h=i@j%k", "a-b_c.d/e:f,g+h=i@j%k"},
		{"1234567890", "1234567890"},
		{"hello world", "'hello world'"},
		{"it's fine", `'it'\''s fine'`},
		{"$HOME", "'$HOME'"},
		{"a;b", "'a;b'"},
	}
	for _, c := range cases {
		if got := ShellQuote(c.in); got != c.want {
			t.Errorf("ShellQuote(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestEchoCommand(t *testing.T) {
	cases := []struct {
		name string
		bin  string
		args []string
		want string
	}{
		{
			name: "basename and quoting",
			bin:  "/usr/bin/podman",
			args: []string{"run", "hello world", "debian:latest"},
			want: "podman run 'hello world' debian:latest",
		},
		{
			name: "escapes single quote",
			bin:  "podman",
			args: []string{"ps", "it's"},
			want: `podman ps 'it'\''s'`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := EchoCommand(c.bin, c.args); got != c.want {
				t.Fatalf("EchoCommand = %q, want %q", got, c.want)
			}
		})
	}
}
