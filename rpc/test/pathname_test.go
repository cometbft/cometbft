package rpctest

import "testing"

func TestSanitizePathname(t *testing.T) {
	tests := []struct {
		name string
		path string
		want string
	}{
		{
			name: "unix",
			path: "/home/runner/work/cometbft/cometbft",
			want: "_home_runner_work_cometbft_cometbft",
		},
		{
			name: "windows volume",
			path: `C:\Users\runner\project`,
			want: "C__Users_runner_project",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizePathname(tt.path); got != tt.want {
				t.Fatalf("sanitizePathname(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
