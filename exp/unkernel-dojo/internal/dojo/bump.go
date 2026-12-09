package dojo

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Upstream is where a new pin comes from: GitHub's API (the latest
// release and its commit), release downloads (page.json) and codeload
// (the source tarball). The zero value uses github.com, or $GITHUB_API_URL
// and $GITHUB_SERVER_URL as GitHub Actions sets them.
type Upstream struct {
	API, Web, Codeload string
	Token              string // optional; raises the API rate limit
}

func (u Upstream) api() string {
	return strings.TrimRight(cmp.Or(u.API, os.Getenv("GITHUB_API_URL"), "https://api.github.com"), "/")
}

func (u Upstream) web() string {
	return strings.TrimRight(cmp.Or(u.Web, os.Getenv("GITHUB_SERVER_URL"), "https://github.com"), "/")
}

func (u Upstream) codeload() string {
	return strings.TrimRight(cmp.Or(u.Codeload, "https://codeload.github.com"), "/")
}

func (u Upstream) call(ctx context.Context, url, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if u.Token != "" {
			req.Header.Set("Authorization", "Bearer "+u.Token)
		}
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp, nil
}

// Latest returns the tag of repo's latest release (not a draft or
// prerelease).
func (u Upstream) Latest(ctx context.Context, repo string) (string, error) {
	resp, err := u.call(ctx, u.api()+"/repos/"+repo+"/releases/latest", "application/vnd.github+json")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var rel struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", err
	}
	if !tagName.MatchString(rel.TagName) {
		return "", fmt.Errorf("latest release of %s has a bad tag %q", repo, rel.TagName)
	}
	return rel.TagName, nil
}

// PinFor builds the pin for tag: it resolves the tag's commit, and hashes
// GitHub's source tarball of that commit and the release's page.json.
func (u Upstream) PinFor(ctx context.Context, repo, tag string) (Pin, *PageManifest, error) {
	pin := Pin{Repo: repo, Tag: tag}
	resp, err := u.call(ctx, u.api()+"/repos/"+repo+"/commits/"+tag, "application/vnd.github.sha")
	if err != nil {
		return pin, nil, err
	}
	sha, err := io.ReadAll(io.LimitReader(resp.Body, 100))
	resp.Body.Close()
	if err != nil {
		return pin, nil, err
	}
	pin.Commit = strings.TrimSpace(string(sha))
	// unkernel's tags end in the short commit (v0.3.0-261208-e33fa0c).
	if i := strings.LastIndex(tag, "-"); i > 0 && len(tag)-i-1 >= 7 && hexShort(tag[i+1:]) && !strings.HasPrefix(pin.Commit, tag[i+1:]) {
		return pin, nil, fmt.Errorf("%s resolves to commit %s, which its name does not match", tag, pin.Commit)
	}
	var page []byte
	pin.PageSHA256, page, err = u.hash(ctx, u.web()+"/"+repo+"/releases/download/"+tag+"/page.json", true)
	if err != nil {
		return pin, nil, err
	}
	var m PageManifest
	if err := json.Unmarshal(page, &m); err != nil {
		return pin, nil, fmt.Errorf("page.json: %w", err)
	}
	if m.Tag != tag {
		return pin, nil, fmt.Errorf("page.json is for %s, not %s", m.Tag, tag)
	}
	if err := m.Valid(); err != nil {
		return pin, nil, err
	}
	if pin.SourceSHA256, _, err = u.hash(ctx, u.codeload()+"/"+repo+"/tar.gz/"+pin.Commit, false); err != nil {
		return pin, nil, err
	}
	return pin, &m, pin.Validate()
}

func hexShort(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

// hash returns the SHA-256 of url's body, and the body if keep.
func (u Upstream) hash(ctx context.Context, url string, keep bool) (string, []byte, error) {
	resp, err := u.call(ctx, url, "")
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	h := sha256.New()
	var body strings.Builder
	w := io.Writer(h)
	if keep {
		w = io.MultiWriter(h, &body)
	}
	if _, err := io.Copy(w, resp.Body); err != nil {
		return "", nil, fmt.Errorf("GET %s: %w", url, err)
	}
	return hex.EncodeToString(h.Sum(nil)), []byte(body.String()), nil
}
