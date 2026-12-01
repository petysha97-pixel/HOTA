package service

import "testing"

func TestValidateProjectRepo(t *testing.T) {
	for _, value := range []string{"https://github.com/owner/repo", "https://github.com/owner/repo.git", " https://GITHUB.COM/owner/repo/ ", "", "   "} {
		if _, err := ValidateProjectRepo(value); err != nil {
			t.Fatalf("valid link rejected: %q %v", value, err)
		}
	}
	for _, value := range []string{"javascript:alert(1)", "http://github.com/owner/repo", "https://evil.example/owner/repo", "https://github.com.evil.example/owner/repo", "https://github.com@evil.example/owner/repo", "https://user:token@github.com/owner/repo", "https://github.com:443/owner/repo", "https://github.com/owner/repo?token=secret", "https://github.com/owner/repo#readme", "https://github.com/owner/repo/tree/main", "https://github.com/owner", "https://github.com/owner/..", "https://github.com//owner/repo", "https://github.com/owner/%72epo", "https://github.com/owner/repo%0a", "https://github.com/owner/re\npo"} {
		if normalized, err := ValidateProjectRepo(value); err == nil {
			t.Fatalf("unsafe link accepted: %q -> %q", value, normalized)
		}
	}
}
