package updater

import "context"

const (
	appFeedURL = "https://api.github.com/repos/MosaabGalmod/laragal/releases/latest"
	// AppDownloadPage is fixed so a tampered feed cannot send the user elsewhere
	AppDownloadPage = "https://github.com/MosaabGalmod/laragal/releases/latest"
)

// NewerAppRelease returns the published LaraGal version when it is newer than current, else ""
func NewerAppRelease(ctx context.Context, current string, fetch func(context.Context, string) ([]byte, error)) string {
	if fetch == nil {
		fetch = httpFetch
	}
	data, err := fetch(ctx, appFeedURL)
	if err != nil {
		return ""
	}
	// the executable appears only once the release build has finished
	rel, ok := parseGitHubRelease(data, "laragal.exe")
	if !ok || !IsVersionNewer(current, rel.Version) {
		return ""
	}
	return rel.Version
}
