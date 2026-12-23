package updater

import (
	"context"
	"errors"
	"testing"
)

func TestNewerAppRelease(t *testing.T) {
	feed := `{"tag_name":"v1.2.0","assets":[{"name":"laragal.exe","browser_download_url":"https://example/x.exe"}]}`
	fetch := func(body string, err error) func(context.Context, string) ([]byte, error) {
		return func(context.Context, string) ([]byte, error) { return []byte(body), err }
	}
	for name, c := range map[string]struct {
		current, body, want string
		err                 error
	}{
		"older install":           {"1.1.1", feed, "1.2.0", nil},
		"up to date":              {"1.2.0", feed, "", nil},
		"local build is ahead":    {"1.3.0", feed, "", nil},
		"release still uploading": {"1.1.1", `{"tag_name":"v1.2.0","assets":[]}`, "", nil},
		"offline":                 {"1.1.1", "", "", errors.New("no network")},
	} {
		if got := NewerAppRelease(context.Background(), c.current, fetch(c.body, c.err)); got != c.want {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}
