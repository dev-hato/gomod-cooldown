package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/dev-hato/gomod-cooldown/internal/availability"
	"github.com/dev-hato/gomod-cooldown/internal/privateproxy"
	"github.com/dev-hato/gomod-cooldown/internal/proxy"
	"golang.org/x/mod/module"
)

const (
	goEnvKey     = "GOENV"
	goSettingOff = "off"
	onWindows    = runtime.GOOS == "windows"
)

type privateAccess struct {
	patterns  string
	childEnv  []string
	transport http.RoundTripper
	dir       string
}

func (p *privateAccess) close() error {
	if err := os.RemoveAll(p.dir); err != nil {
		return fmt.Errorf("remove private module workspace: %w", err)
	}
	return nil
}

func newPrivateAccess(ctx context.Context, opts Options, env []string) (*privateAccess, error) {
	upstream, err := proxy.ParseUpstream(opts.Upstream)
	if err != nil {
		return nil, fmt.Errorf("configure private module routing: %w", err)
	}
	goExecutable, err := exec.LookPath("go")
	if err != nil {
		return nil, fmt.Errorf("private module routing requires go on PATH: %w", err)
	}
	dir, err := makePrivateWorkspace()
	if err != nil {
		return nil, err
	}
	p := &privateAccess{dir: dir}
	ready := false
	defer func() {
		if !ready {
			_ = p.close()
		}
	}()
	// Keep Go from finding a caller's go.mod even when TMPDIR is inside a module.
	if err = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module gomod-cooldown.invalid/private-fetch\n\ngo 1.18\n"), 0o600); err != nil {
		return nil, fmt.Errorf("initialize private module workspace: %w", err)
	}
	backendEnv := withEnvironment(env, map[string]string{
		"GO111MODULE": "on", "GOFLAGS": "-modcacherw", "GOWORK": goSettingOff, "GOTOOLCHAIN": "local",
		"GOPROXY": "direct", "GOSUMDB": goSettingOff, "GOMODCACHE": filepath.Join(dir, "modcache"),
		"TMPDIR": filepath.Dir(dir),
	})
	settings, err := privateGoSettings(ctx, goExecutable, backendEnv, opts.UpstreamTimeout)
	if err != nil {
		return nil, err
	}
	// Recomputing the default GOENV from an absolute HOME can change how Go resolves ".." across a symlink.
	if path := settings.GOENV; path != "" && !filepath.IsAbs(path) {
		backendEnv = withEnvironment(backendEnv, map[string]string{goEnvKey: path})
	}
	if err := resolveBackendPaths(backendEnv); err != nil {
		return nil, err
	}
	p.patterns = joinPatterns(settings.GOPRIVATE, settings.GONOPROXY)
	p.childEnv = withEnvironment(env, map[string]string{
		"GONOPROXY": "none",
		// The outer Go command also verifies downloads. Keep routed private paths
		// off the public checksum database, including when GONOSUMDB was explicit.
		"GONOSUMDB": joinPatterns(settings.GONOSUMDB, settings.GOPRIVATE, settings.GONOPROXY),
	})
	p.transport = privateTransport{
		patterns: p.patterns,
		basePath: strings.TrimRight(upstream.Path, "/"),
		direct: privateproxy.New(privateproxy.Config{
			GoExecutable: goExecutable, Dir: dir, Env: backendEnv,
		}),
		public: http.DefaultTransport,
	}
	ready = true
	return p, nil
}

func makePrivateWorkspace() (string, error) {
	tempDir := os.TempDir()
	if !filepath.IsAbs(tempDir) {
		absolute, err := resolveCallerPath(tempDir)
		if err != nil {
			return "", err
		}
		tempDir = absolute
	}
	tempDir, err := filepath.EvalSymlinks(tempDir)
	if err != nil {
		return "", fmt.Errorf("resolve private module temporary directory: %w", err)
	}
	dir, err := os.MkdirTemp(tempDir, "gomod-cooldown-private-")
	if err != nil {
		return "", fmt.Errorf("create private module workspace: %w", err)
	}
	return dir, nil
}

func resolveBackendPaths(backend []string) error {
	for i, entry := range backend {
		key, value, _ := strings.Cut(entry, "=")
		if onWindows {
			key = strings.ToUpper(key)
		}
		settingsPath := key == goEnvKey || key == "HOME" || (onWindows && key == "APPDATA")
		if !settingsPath || value == "" || filepath.IsAbs(value) || (key == goEnvKey && value == goSettingOff) {
			continue
		}
		path, err := resolveCallerPath(value)
		if err != nil {
			return err
		}
		backend[i] = key + "=" + path
	}
	return nil
}

func resolveCallerPath(path string) (string, error) {
	if onWindows {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return "", fmt.Errorf("resolve relative path: %w", err)
		}
		return absolute, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolve relative path: %w", err)
	}
	// Preserve path components so the filesystem resolves symlinks before "..".
	separator := string(filepath.Separator)
	return strings.TrimSuffix(cwd, separator) + separator + path, nil
}

type goPrivateSettings struct {
	GOENV     string
	GOPRIVATE string
	GONOPROXY string
	GONOSUMDB string
}

func privateGoSettings(ctx context.Context, executable string, env []string, timeout time.Duration) (goPrivateSettings, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, executable, "env", "-json", goEnvKey, "GOPRIVATE", "GONOPROXY", "GONOSUMDB")
	cmd.Env = env
	cmd.WaitDelay = time.Second
	body, err := cmd.Output()
	var settings goPrivateSettings
	if err != nil || json.Unmarshal(body, &settings) != nil {
		return goPrivateSettings{}, errors.New("failed to read private module settings from go env")
	}
	return settings, nil
}

// privateTransport routes before any HTTP request is sent to the public proxy.
// Requests for a matching module never fall back to the public transport.
type privateTransport struct {
	patterns string
	basePath string
	direct   http.RoundTripper
	public   http.RoundTripper
}

func (t privateTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	path, ok := strings.CutPrefix(req.URL.Path, t.basePath+"/")
	if !ok {
		return moduleRoundTrip(t.public, req)
	}
	escapedModule, _, hasEndpoint := strings.Cut(path, "/@")
	if !hasEndpoint {
		return moduleRoundTrip(t.public, req)
	}
	modulePath, err := module.UnescapePath(escapedModule)
	if err != nil {
		return nil, fmt.Errorf("invalid module request path: %w", err)
	}
	if !module.MatchPrefixPatterns(t.patterns, modulePath) {
		return moduleRoundTrip(t.public, req)
	}
	directReq := req.Clone(req.Context())
	directReq.URL.Path, directReq.URL.RawPath = "/"+path, ""
	return moduleRoundTrip(t.direct, directReq)
}

func moduleRoundTrip(transport http.RoundTripper, req *http.Request) (*http.Response, error) {
	resp, err := transport.RoundTrip(req)
	if err != nil {
		return resp, fmt.Errorf("module upstream request: %w", err)
	}
	return resp, nil
}

type privateAvailability struct {
	patterns string
	public   availability.Source
}

func (s privateAvailability) AvailableAt(query availability.Query) (availability.Availability, error) {
	source := s.public
	if module.MatchPrefixPatterns(s.patterns, query.Module.Path) {
		source = availability.CommitTimeSource{}
	}
	result, err := source.AvailableAt(query)
	if err != nil {
		return result, fmt.Errorf("module availability: %w", err)
	}
	return result, nil
}

func joinPatterns(patterns ...string) string {
	var unique []string
	for _, pattern := range patterns {
		if pattern != "" && !slices.Contains(unique, pattern) {
			unique = append(unique, pattern)
		}
	}
	return strings.Join(unique, ",")
}

func withEnvironment(env []string, overrides map[string]string) []string {
	result := make([]string, 0, len(env)+len(overrides))
	for _, entry := range env {
		key, _, _ := strings.Cut(entry, "=")
		if _, replace := overrides[key]; !replace {
			result = append(result, entry)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(overrides)) {
		result = append(result, key+"="+overrides[key])
	}
	return result
}
