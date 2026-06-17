package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"runtime"
	"strings"
	"time"

	"github.com/minio/selfupdate"
	"github.com/spf13/cobra"
)

const updateRepo = "happenings-dk/vippsmobilepay-cli"

func init() {
	var checkOnly bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Update vipps to the latest release (over-the-air)",
		Long: `Update vipps in place from the latest GitHub release.

Downloads the binary for this OS/arch, verifies its SHA-256 against the
release checksums, and atomically replaces the running executable. If no
release asset is available it falls back to "go install ...@latest".`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpdate(cmd.Context(), checkOnly)
		},
	}
	cmd.Flags().BoolVar(&checkOnly, "check", false, "only report whether an update is available")
	rootCmd.AddCommand(cmd)
}

type ghAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

type ghRelease struct {
	Tag    string    `json:"tag_name"`
	Assets []ghAsset `json:"assets"`
}

func runUpdate(ctx context.Context, checkOnly bool) error {
	current := resolveVersion()

	rel, err := latestRelease(ctx)
	if err != nil {
		return err
	}
	if rel == nil {
		fmt.Fprintf(os.Stderr, "No published releases yet (current: %s).\n", current)
		if checkOnly {
			return nil
		}
		return goInstallFallback(ctx)
	}

	asset, sums := matchAsset(rel.Assets)

	if checkOnly {
		switch {
		case rel.Tag == current:
			fmt.Printf("vipps is up to date (%s)\n", current)
		case asset == nil:
			fmt.Printf("latest is %s (current %s) — no binary asset for %s/%s; use 'vipps update' to go-install\n",
				rel.Tag, current, runtime.GOOS, runtime.GOARCH)
		default:
			fmt.Printf("update available: %s -> %s\n", current, rel.Tag)
		}
		return nil
	}

	if rel.Tag == current {
		fmt.Printf("vipps is already up to date (%s)\n", current)
		return nil
	}
	if asset == nil {
		fmt.Fprintf(os.Stderr, "No binary asset for %s/%s on release %s; falling back to go install.\n",
			runtime.GOOS, runtime.GOARCH, rel.Tag)
		return goInstallFallback(ctx)
	}

	fmt.Printf("Updating vipps %s -> %s ...\n", current, rel.Tag)
	bin, err := downloadBinary(ctx, asset, sums)
	if err != nil {
		return err
	}
	if err := selfupdate.Apply(bytes.NewReader(bin), selfupdate.Options{}); err != nil {
		if rerr := selfupdate.RollbackError(err); rerr != nil {
			return fmt.Errorf("update failed and rollback failed: %w", rerr)
		}
		return fmt.Errorf("apply update: %w", err)
	}
	fmt.Printf("vipps updated to %s\n", rel.Tag)
	refreshSkill()
	return nil
}

func httpClient() *http.Client { return &http.Client{Timeout: 60 * time.Second} }

func latestRelease(ctx context.Context) (*ghRelease, error) {
	url := "https://api.github.com/repos/" + updateRepo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if tok := os.Getenv("GITHUB_TOKEN"); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("query latest release: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // no releases published
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github releases API: HTTP %d", resp.StatusCode)
	}
	var rel ghRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("decode release: %w", err)
	}
	return &rel, nil
}

// matchAsset finds the archive for this OS/arch and the checksums asset.
func matchAsset(assets []ghAsset) (archive *ghAsset, checksums *ghAsset) {
	wantOS := runtime.GOOS
	wantArch := runtime.GOARCH
	for i := range assets {
		a := &assets[i]
		name := strings.ToLower(a.Name)
		if strings.Contains(name, "checksum") {
			checksums = a
			continue
		}
		if strings.Contains(name, wantOS) && strings.Contains(name, wantArch) &&
			(strings.HasSuffix(name, ".tar.gz") || strings.HasSuffix(name, ".zip")) {
			archive = a
		}
	}
	return archive, checksums
}

func downloadBinary(ctx context.Context, asset, sums *ghAsset) ([]byte, error) {
	raw, err := fetch(ctx, asset.URL)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", asset.Name, err)
	}
	if sums != nil {
		if err := verifyChecksum(ctx, asset.Name, raw, sums); err != nil {
			return nil, err
		}
	}
	bin, err := extractBinary(asset.Name, raw)
	if err != nil {
		return nil, err
	}
	return bin, nil
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func verifyChecksum(ctx context.Context, name string, data []byte, sums *ghAsset) error {
	raw, err := fetch(ctx, sums.URL)
	if err != nil {
		return fmt.Errorf("download checksums: %w", err)
	}
	want := ""
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			want = strings.ToLower(fields[0])
			break
		}
	}
	if want == "" {
		return fmt.Errorf("no checksum entry for %s", name)
	}
	got := sha256.Sum256(data)
	if hex.EncodeToString(got[:]) != want {
		return fmt.Errorf("checksum mismatch for %s", name)
	}
	return nil
}

// extractBinary pulls the vipps executable out of a .tar.gz or .zip archive.
func extractBinary(name string, data []byte) ([]byte, error) {
	exe := "vipps"
	if runtime.GOOS == "windows" {
		exe = "vipps.exe"
	}
	if strings.HasSuffix(strings.ToLower(name), ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return nil, fmt.Errorf("open zip: %w", err)
		}
		for _, f := range zr.File {
			if path.Base(f.Name) == exe {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close() //nolint:errcheck
				return io.ReadAll(rc)
			}
		}
		return nil, fmt.Errorf("%s not found in archive", exe)
	}

	gzr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	defer gzr.Close() //nolint:errcheck
	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar: %w", err)
		}
		if path.Base(hdr.Name) == exe {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("%s not found in archive", exe)
}

// goInstallFallback updates via the Go toolchain when no binary asset applies.
func goInstallFallback(ctx context.Context) error {
	if _, err := exec.LookPath("go"); err != nil {
		return fmt.Errorf("no binary asset and Go toolchain not found; reinstall with:\n  curl -fsSL https://raw.githubusercontent.com/%s/main/scripts/install.sh | bash", updateRepo)
	}
	fmt.Println("Updating via: go install " + updateRepo + "/cmd/vipps@latest")
	c := exec.CommandContext(ctx, "go", "install", updateRepo+"/cmd/vipps@latest")
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		return fmt.Errorf("go install: %w", err)
	}
	fmt.Println("vipps updated via go install.")
	refreshSkill()
	return nil
}
