package middleware

import "testing"

func TestIsPublicPathDocsAndConsoleAssets(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/docs", true},
		{"/docs/openapi.yaml", true},
		{"/app.js", true},
		{"/router.js", true},
		{"/layout/AppShell.js", true},
		{"/pages/DashboardPage.js", true},
		{"/send/message", false},
		{"/me", false},
	}

	for _, tc := range tests {
		if got := isPublicPath(tc.path); got != tc.want {
			t.Fatalf("isPublicPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
