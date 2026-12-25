package install

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/alecthomas/kong"
)

const (
	GitHubAPI       = "https://api.github.com/repos/Alia5/VIIPER"
	GitHubAssets    = "https://github.com/Alia5/VIIPER/releases/download"
	apiTimeout      = 10 * time.Second
	downloadTimeout = 10 * time.Minute
)

//go:embed bundle
var bundle embed.FS

type Target struct {
	Source     string
	Exe        string
	Version    string
	Latest     string
	Prerelease bool
	API        string
	Assets     string
	TempDir    string
	ConfigDir  string
	Quiet      bool
	Launch     func(*exec.Cmd) error
}

type step struct {
	label    string
	help     string
	option   string
	optional bool
	enabled  bool
	run      func(*Target) error
	err      error
}

type release struct {
	TagName    string `json:"tag_name"`
	Name       string `json:"name"`
	Prerelease bool   `json:"prerelease"`
}

var (
	ErrGoRun                 = errors.New("cannot install from 'go run'")
	ErrNoRelease             = errors.New("no release found")
	ErrRebootRequired        = errors.New("restart the system to finish installing USBIP")
	ErrViiperRestartRequired = errors.New("VIIPER must restart to finish the update")
	ErrCanceled              = errors.New("VIIPER setup canceled")

	client = &http.Client{
		Timeout: apiTimeout,
	}
	downloadClient = &http.Client{
		Timeout: downloadTimeout,
	}
	versionRe = regexp.MustCompile(`v?(\d+(?:\.\d+)*)(?:-(\d+)-g[0-9a-f]+)?`)
)

func (r release) version() string {
	if r.Prerelease {
		return r.Name
	}

	return r.TagName
}

func (s step) shouldRun(flags map[string]*kong.Flag) bool {
	if s.option != "" {
		return flags[s.option].Target.Bool()
	}

	return !s.optional || s.enabled
}

func Run(t Target, uninstall bool, flags map[string]*kong.Flag) error {
	if strings.Contains(t.Source, "go-build") {
		return ErrGoRun
	}
	t.Quiet = true
	steps := installSteps
	if uninstall {
		steps = uninstallSteps
	}
	var pendingReboot error
	for _, step := range steps {
		if !step.shouldRun(flags) {
			continue
		}
		slog.Info(step.label)
		err := step.run(&t)
		if errors.Is(err, ErrRebootRequired) {
			pendingReboot = err

			continue
		}
		if err != nil && step.optional {
			slog.Warn(step.label, "error", err)

			continue
		}
		if err != nil {
			return err
		}
	}
	if uninstall {
		slog.Info("VIIPER uninstalled")
	} else {
		slog.Info("VIIPER installed", "exe", t.Exe, "version", t.Version)
	}

	return pendingReboot
}

func checkLatest(t *Target) error {
	r, err := latest(*t, false)
	if err != nil {
		return err
	}
	t.Latest = r.TagName
	slog.Info("latest release", "version", t.Latest)

	return nil
}

func downloadLatest(t *Target) error {
	if !ShouldUpdate(t.Version, t.Latest) {
		slog.Info("no newer release", "version", t.Version)

		return nil
	}
	exe, err := download(*t, t.Latest)
	if err != nil {
		return err
	}
	t.Source = exe
	t.Version = t.Latest

	return nil
}

func latest(t Target, prerelease bool) (release, error) {
	url := t.API + "/releases/latest"
	if prerelease {
		url = t.API + "/releases"
	}
	resp, err := client.Get(url)
	if err != nil {
		return release{}, err
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return release{}, fmt.Errorf("%s: status %d", url, resp.StatusCode)
	}
	if !prerelease {
		var r release
		err = json.NewDecoder(resp.Body).Decode(&r)

		return r, err
	}
	var releases []release
	err = json.NewDecoder(resp.Body).Decode(&releases)
	if err != nil {
		return release{}, err
	}
	if len(releases) == 0 {
		return release{}, ErrNoRelease
	}

	newest := releases[0]
	for _, r := range releases[1:] {
		if ShouldUpdate(newest.version(), r.version()) {
			newest = r
		}
	}

	return newest, nil
}

func download(t Target, tag string) (string, error) {
	exe := filepath.Join(t.TempDir, exeName)

	return exe, downloadFile(fmt.Sprintf("%s/%s/viiper-%s-%s%s", t.Assets, tag, runtime.GOOS, runtime.GOARCH, filepath.Ext(exeName)), exe)
}

func parseVersion(s string) []int {
	m := versionRe.FindStringSubmatch(s)
	if m == nil {
		return nil
	}
	var parts []int
	for p := range strings.SplitSeq(m[1], ".") {
		n, _ := strconv.Atoi(p)
		parts = append(parts, n)
	}
	if m[2] != "" {
		n, _ := strconv.Atoi(m[2])
		parts = append(parts, n)
	}

	return parts
}

func ShouldUpdate(version, latest string) bool {
	if version == "" {
		return true
	}
	current := parseVersion(version)
	if current == nil {
		return false
	}
	available := parseVersion(latest)
	for i := range max(len(current), len(available)) {
		currentPart := 0
		if i < len(current) {
			currentPart = current[i]
		}
		availablePart := 0
		if i < len(available) {
			availablePart = available[i]
		}
		if currentPart != availablePart {
			return currentPart < availablePart
		}
	}

	return false
}

func writeFile(path string, content []byte) error {
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		return err
	}
	slog.Info("writing file", "path", path)

	return os.WriteFile(path, content, 0o755)
}

func copyFile(source, path string) error {
	if source == path {
		slog.Info("file already in place", "path", path)

		return nil
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	old := path + ".old"
	_ = os.Remove(old)
	err = os.Rename(path, old)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	err = writeFile(path, content)
	if err != nil {
		_ = os.Rename(old, path)
	}

	return err
}

func downloadFile(url, path string) error {
	slog.Info("downloading", "url", url)
	resp, err := downloadClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: status %d", url, resp.StatusCode)
	}
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return writeFile(path, content)
}
