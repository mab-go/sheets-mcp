package auth

import (
	"slices"
	"testing"
)

// TestBrowserCommand checks each platform's opener gets the consent URL as a
// single argument, & separators intact.
func TestBrowserCommand(t *testing.T) {
	t.Parallel()

	const url = "https://accounts.google.com/o/oauth2/auth?client_id=x&redirect_uri=http%3A%2F%2Flocalhost%3A1234%2Fcallback&state=s"

	for _, tc := range []struct {
		goos     string
		wantName string
		wantArgs []string
	}{
		{"linux", "xdg-open", []string{url}},
		{"windows", "rundll32", []string{"url.dll,FileProtocolHandler", url}},
	} {
		t.Run(tc.goos, func(t *testing.T) {
			t.Parallel()
			name, args := browserCommand(tc.goos, url)
			if name != tc.wantName || !slices.Equal(args, tc.wantArgs) {
				t.Errorf("browserCommand(%q) = %q %q, want %q %q", tc.goos, name, args, tc.wantName, tc.wantArgs)
			}
		})
	}
}
