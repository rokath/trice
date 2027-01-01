// SPDX-License-Identifier: MIT

package scripts_test

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// checkoutBuildFixture runs the real installer with metadata/tool doubles. Go
// records local package arguments without installing into any host directory.
func checkoutBuildFixture(t *testing.T) string {
	t.Helper()
	root := scriptFixture(t, "scripts/buildTriceTool.sh")
	writeFixture(t, root, "bin/git", `#!/bin/sh
case "$1" in
  remote) echo 'fixture/trice' ;;
  rev-parse) echo 'fixture' ;;
  describe) exit 1 ;;
  diff) exit 0 ;;
  *) exit 94 ;;
esac
`)
	writeFixture(t, root, "bin/date", "#!/bin/sh\necho 20261014-120000\n")
	writeFixture(t, root, "bin/go", `#!/bin/sh
set -eu
case "$1" in
  env)
    case "$2" in
      GOEXE) printf '%s\n' "$FIXTURE_EXE" ;;
      GOHOSTOS) printf '%s\n' "$FIXTURE_HOST" ;;
      GOBIN) printf '%s\n' "${FIXTURE_GOBIN:-}" ;;
      GOPATH) printf '%s\n' "$FIXTURE_GOPATH" ;;
      *) exit 95 ;;
    esac
    ;;
  install) printf '%s\n' "$@" > go-install.args ;;
  *) exit 96 ;;
esac
`)
	return root
}

// TestCheckoutBuildInstallTargets covers native path-list rules independently
// of the test host. Phantom paths are inspected but never created or installed.
func TestCheckoutBuildInstallTargets(t *testing.T) {
	for _, tc := range []struct {
		name, host, gobin, envGobin, gopath, destination, suffix string
	}{
		{"linux_first_gopath", "linux", "", "", "/r14-fixture/first path:/r14-fixture/second", "/r14-fixture/first path/bin", ""},
		{"macos_first_gopath", "darwin", "", "", "/r14-fixture/first:/r14-fixture/second", "/r14-fixture/first/bin", ""},
		{"windows_single_drive", "windows", "", "", "C:/r14-fixture/Go workspace", "C:/r14-fixture/Go workspace/bin", ".exe"},
		{"windows_drive_list", "windows", "", "", "C:/r14-fixture/first path;D:/r14-fixture/second", "C:/r14-fixture/first path/bin", ".exe"},
		{"windows_backslashes", "windows", "", "", `C:\r14-fixture\first path;D:\r14-fixture\second`, `C:\r14-fixture\first path/bin`, ".exe"},
		{"windows_unc_list", "windows", "", "", `\\r14-fixture\share\first;\\r14-fixture\share\second`, `\\r14-fixture\share\first/bin`, ".exe"},
		{"configured_gobin", "linux", "", "/r14-fixture/configured tools", "/r14-fixture/unused", "/r14-fixture/configured tools", ""},
		{"environment_gobin_takes_precedence", "windows", "C:/r14-fixture/environment tools", "C:/r14-fixture/unused", "C:/r14-fixture/unused", "C:/r14-fixture/environment tools", ".exe"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := checkoutBuildFixture(t)
			out, err := runFixture(t, root, "bash scripts/buildTriceTool.sh", map[string]string{
				"GOBIN": tc.gobin, "GOROOT": "", "FIXTURE_GOBIN": tc.envGobin,
				"FIXTURE_GOPATH": tc.gopath, "FIXTURE_HOST": tc.host, "FIXTURE_EXE": tc.suffix,
			})
			assert.NoError(t, err, out)
			for _, tool := range []string{"trice", "tlog"} {
				assert.Regexp(t, `(?m)^Installed `+tool+` target: +`+regexp.QuoteMeta(tc.destination+"/"+tool+tc.suffix)+`$`, out)
			}
			data, readErr := os.ReadFile(filepath.Join(root, "go-install.args"))
			assert.NoError(t, readErr)
			assert.True(t, strings.HasSuffix(string(data), "\n./cmd/trice\n./cmd/tlog\n"), "both tools must install from the current checkout: %s", data)
		})
	}
}

// TestCheckoutBuildProtectsBothTools proves that GOPATH resolution protects an
// existing trice or tlog before either build starts, including a Windows drive.
func TestCheckoutBuildProtectsBothTools(t *testing.T) {
	for _, tool := range []string{"trice", "tlog"} {
		t.Run(tool, func(t *testing.T) {
			root := checkoutBuildFixture(t)
			suffix := ""
			if runtime.GOOS == "windows" {
				suffix = ".exe"
			}
			name := "Go workspace/bin/" + tool + suffix
			writeFixture(t, root, name, "previous installation\n")
			out, err := runFixture(t, root, "bash scripts/buildTriceTool.sh", map[string]string{
				"GOBIN": "", "GOROOT": "", "FIXTURE_GOBIN": "",
				"FIXTURE_GOPATH": filepath.ToSlash(filepath.Join(root, "Go workspace")),
				"FIXTURE_HOST":   runtime.GOOS, "FIXTURE_EXE": suffix,
			})
			assert.Error(t, err, out)
			assert.Contains(t, out, "Refusing to overwrite existing target in non-interactive mode:")
			assert.Contains(t, out, "Use --force to overwrite")
			assert.NoFileExists(t, filepath.Join(root, "go-install.args"), "neither tool may be installed before overwrite approval")
			data, readErr := os.ReadFile(filepath.Join(root, name))
			assert.NoError(t, readErr)
			assert.Equal(t, "previous installation\n", string(data))
		})
	}
}

// TestReleaseAuditSelectsRequestedTag executes the real resolver/download step.
// Its GH double refuses an omitted/different tag, so latest fallback cannot pass.
func TestReleaseAuditSelectsRequestedTag(t *testing.T) {
	// Assert the required asset names as well as the count, so substituting or
	// dropping either EPUB cannot pass by preserving the number of downloads.
	requiredAssets := []string{
		"trice_tool_linux_amd64.tar.gz", "trice_tool_darwin_amd64.tar.gz", "trice_tool_windows_amd64.zip",
		"trice_target_sources_*.zip", "trice_*_amd64.deb", "trice_*_amd64.rpm", "trice_*_amd64.apk",
		"TriceReferenceManual.pdf", "TriceUserManual.pdf", "TriceReferenceManual.epub", "TriceUserManual.epub",
	}
	for _, tc := range []struct {
		name, requested, published, missingAsset    string
		prerelease, draft, missing, extraAssets, ok bool
	}{
		{name: "beta_selected_explicitly", requested: "v2.0.0-beta-1", published: "v2.0.0-beta-1", prerelease: true, ok: true},
		{name: "stable_selected_explicitly", requested: "v2.0.0", published: "v2.0.0", ok: true},
		{name: "multiple_assets_with_spaces", requested: "v2.0.0", published: "v2.0.0", extraAssets: true, ok: true},
		{name: "missing_downloaded_sources", requested: "v2.0.0", published: "v2.0.0", missingAsset: "trice_target_sources_*.zip"},
		{name: "missing_downloaded_manual", requested: "v2.0.0", published: "v2.0.0", missingAsset: "TriceUserManual.pdf"},
		{name: "missing_downloaded_user_epub", requested: "v2.0.0", published: "v2.0.0", missingAsset: "TriceUserManual.epub"},
		{name: "missing_downloaded_reference_epub", requested: "v2.0.0", published: "v2.0.0", missingAsset: "TriceReferenceManual.epub"},
		{name: "missing_tag_stops_before_api"},
		{name: "invalid_tag_stops_before_api", requested: "bad tag"},
		{name: "missing_release_stops_before_downloads", requested: "v2.0.0-beta-1", missing: true},
		{name: "draft_stops_before_downloads", requested: "v2.0.0-beta-1", published: "v2.0.0-beta-1", prerelease: true, draft: true},
		{name: "wrong_release_stops_before_downloads", requested: "v2.0.0-beta-1", published: "v1.3.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := exec.LookPath("jq"); err != nil {
				t.Skip("jq is required to execute the release audit resolver")
			}
			root := t.TempDir()
			writeFixture(t, root, "bin/gh", `#!/bin/sh
set -eu
printf '%s\n' "$*" >> gh.calls
[ "$3" = "$RELEASE_TAG" ] || { echo unexpected-release >&2; exit 97; }
case "$1 $2" in
  'release view')
    [ "$MISSING_RELEASE" = false ] || { echo unavailable >&2; exit 23; }
    printf '{"tagName":"%s","isPrerelease":%s,"isDraft":%s}\n' "$PUBLISHED_TAG" "$PRERELEASE" "$DRAFT"
    ;;
  'release download')
    shift 3
    pattern= directory=
    while [ "$#" -gt 0 ]; do
      case "$1" in
        --pattern) pattern=$2; shift 2 ;;
        --dir) directory=$2; shift 2 ;;
        *) shift ;;
      esac
    done
    mkdir -p "$directory"
    # Simulate an incomplete successful download so validation must catch it.
    [ "$pattern" != "$MISSING_ASSET" ] || exit 0
    filename=$(printf '%s' "$pattern" | sed 's/\*/fixture/g')
    printf 'artifact\n' > "$directory/$filename"
    if [ "$EXTRA_ASSETS" = true ] && [ "$pattern" = 'trice_target_sources_*.zip' ]; then
      printf 'artifact\n' > "$directory/trice_target_sources_fixture extra.zip"
    fi
    ;;
  *) exit 98 ;;
esac
`)
			outputFile := filepath.Join(root, "outputs")
			env := map[string]string{
				"RELEASE_TAG": tc.requested, "PUBLISHED_TAG": tc.published,
				"PRERELEASE": booleanText(tc.prerelease), "DRAFT": booleanText(tc.draft), "MISSING_RELEASE": booleanText(tc.missing),
				"MISSING_ASSET": tc.missingAsset, "EXTRA_ASSETS": booleanText(tc.extraAssets),
				"GITHUB_OUTPUT": outputFile, "GITHUB_REPOSITORY": "fixture/trice",
			}
			// Keep the macOS Bash 3.2 regression observable on newer Bash hosts too.
			command := "enable -n mapfile 2>/dev/null || true\n" + workflowShellStep(t, "release-audit.yml", "Resolve and download selected release assets")
			out, err := runFixture(t, root, command, env)
			if tc.ok {
				assert.NoError(t, err, out)
				outputs, readErr := os.ReadFile(outputFile)
				assert.NoError(t, readErr)
				assert.Equal(t, "tag="+tc.requested+"\nprerelease="+booleanText(tc.prerelease)+"\n", string(outputs))
				calls, readErr := os.ReadFile(filepath.Join(root, "gh.calls"))
				assert.NoError(t, readErr)
				assert.Contains(t, string(calls), "release view "+tc.requested+" --repo fixture/trice")
				assert.Equal(t, len(requiredAssets), strings.Count(string(calls), "release download "+tc.requested+" "))
				for _, asset := range requiredAssets {
					assert.Contains(t, string(calls), "release download "+tc.requested+" --repo fixture/trice --pattern "+asset+" --dir release-assets\n")
				}
				assert.Contains(t, out, "OK downloaded: trice_target_sources_*.zip")
				if tc.extraAssets {
					assert.Contains(t, out, "  release-assets/trice_target_sources_fixture.zip\n")
					assert.Contains(t, out, "  release-assets/trice_target_sources_fixture extra.zip\n")
				}
			} else if tc.missingAsset != "" {
				assert.Error(t, err, out)
				assert.Contains(t, out, "::error::no downloaded release asset matches: "+tc.missingAsset)
				assert.Contains(t, out, "release-assets/trice_tool_linux_amd64.tar.gz", "list nearby downloaded assets on failure")
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "::error::")
				assert.NoFileExists(t, outputFile)
				assert.NoDirExists(t, filepath.Join(root, "release-assets"))
				if tc.requested == "" || tc.requested == "bad tag" {
					assert.NoFileExists(t, filepath.Join(root, "gh.calls"))
				}
			}
		})
	}
}

// releasePDFSetupFixture isolates the real setup and snapshot scripts. Tool
// doubles refuse rendering and stop the release after checking a captured hook.
func releasePDFSetupFixture(t *testing.T, installed bool) string {
	t.Helper()
	root := scriptFixture(t, "scripts/_100_test_common.sh", "scripts/_320_generate_trice_user_manual_pdf.sh", "scripts/_610_test_goreleaser_snapshot.sh")
	writeFixture(t, root, "docs/TriceUserManual.md", "# User Manual\n")
	writeFixture(t, root, "docs/rm/README.md", "# Reference Manual\n")
	writeFixture(t, root, "docs/ref/fixture.txt", "reference\n")
	writeFixture(t, root, "docs/TriceUserManual.pdf", "existing user PDF\n")
	writeFixture(t, root, "docs/TriceReferenceManual.pdf", "existing reference PDF\n")
	writeFixture(t, root, "fixture-stitchmd", "#!/bin/sh\n[ \"$1\" = -version ] || { touch render-called; exit 96; }\necho 'stitchmd 0.9.0'\n")
	if installed {
		writeFixture(t, root, "bin/stitchmd", "#!/bin/sh\n[ \"$1\" = -version ] || { touch render-called; exit 96; }\necho 'stitchmd 0.9.0'\n")
	} else {
		// Shadow any host installation so a version mismatch always needs consent.
		writeFixture(t, root, "bin/stitchmd", "#!/bin/sh\necho 'stitchmd 0.8.0'\n")
	}
	writeFixture(t, root, "bin/npx", "#!/bin/sh\n[ \"$1\" = --version ] && { echo fixture; exit 0; }\ntouch render-called\nexit 96\n")
	// PDF setup verifies Node before preparing captured release hooks. Model
	// the selected runtime so this fixture never attempts a real download.
	writeFixture(t, root, "bin/node", `#!/bin/sh
if [ "${2:-}" = pins ]; then printf '1.2.3\t4.5.6\t7.8.9\n'; else echo v26.12.1; fi
`)
	for _, tool := range []string{"tar", "unzip"} {
		writeFixture(t, root, "bin/"+tool, "#!/bin/sh\necho fixture\n")
	}
	writeFixture(t, root, "bin/go", `#!/bin/sh
set -eu
[ "$1" = install ] || exit 97
printf '%s\n' "$2" > go-installed
[ "${FAIL_INSTALL:-0}" = 0 ] || exit 23
cp fixture-stitchmd "$GOBIN/stitchmd"
chmod +x "$GOBIN/stitchmd"
`)
	writeFixture(t, root, "bin/goreleaser", `#!/bin/sh
set -eu
if [ "$1" = --version ]; then echo 'GitVersion: 2.18.3'; exit 0; fi
[ "$*" = 'release --snapshot --clean' ] || exit 98
touch release-called
# A captured hook has no stdin; the caller must already have prepared its tools.
bash scripts/_320_generate_trice_user_manual_pdf.sh setup </dev/null
echo 'captured hook found prepared PDF tools'
exit 23
`)
	return root
}

// TestReleasePDFSetupPreservesOutputs verifies that preflight never assembles
// or renders either manual and rejects invalid modes before changing artifacts.
func TestReleasePDFSetupPreservesOutputs(t *testing.T) {
	for _, mode := range []string{"setup", "unexpected"} {
		t.Run(mode, func(t *testing.T) {
			root := releasePDFSetupFixture(t, true)
			out, err := runFixture(t, root, "bash scripts/_320_generate_trice_user_manual_pdf.sh "+mode, nil)
			if mode == "setup" {
				assert.NoError(t, err, out)
				assert.Contains(t, out, "Manual PDF prerequisites ready: stitchmd 0.9.0 and npx.")
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "Usage:")
			}
			for name, want := range map[string]string{"TriceUserManual": "existing user PDF\n", "TriceReferenceManual": "existing reference PDF\n"} {
				data, readErr := os.ReadFile(filepath.Join(root, "docs", name+".pdf"))
				assert.NoError(t, readErr)
				assert.Equal(t, want, string(data))
			}
			assert.NoFileExists(t, filepath.Join(root, "render-called"))
			assert.NoFileExists(t, filepath.Join(root, "go-installed"))
		})
	}
}

// TestReleaseSnapshotPreparesToolsBeforeHooks covers existing tools, consent,
// EOF, CI refusal and install failure before any release hooks can mutate sources.
func TestReleaseSnapshotPreparesToolsBeforeHooks(t *testing.T) {
	for _, tc := range []struct {
		name, answer, failInstall string
		installed, ci, proceeds   bool
	}{
		{name: "already_installed", installed: true, proceeds: true},
		{name: "approved_local_install", answer: "yes\n", proceeds: true},
		{name: "declined_install", answer: "no\n"},
		{name: "no_input"},
		{name: "failed_install", answer: "yes\n", failInstall: "1"},
		{name: "ci_does_not_install", answer: "yes\n", ci: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := releasePDFSetupFixture(t, tc.installed)
			out, err := runFixture(t, root, "printf '%s' \"$TOOL_REPLY\" | bash scripts/_610_test_goreleaser_snapshot.sh", map[string]string{
				"TOOL_REPLY": tc.answer, "CI": booleanText(tc.ci), "FAIL_INSTALL": tc.failInstall,
			})
			assert.Error(t, err, "the release double deliberately stops before building artifacts: %s", out)
			if tc.proceeds {
				assert.FileExists(t, filepath.Join(root, "release-called"))
				assert.Contains(t, out, "captured hook found prepared PDF tools")
			} else {
				assert.NoFileExists(t, filepath.Join(root, "release-called"))
				assert.Contains(t, out, "FAIL: manual PDF prerequisites unavailable; snapshot build was not started")
			}
			if tc.answer == "yes\n" && !tc.ci {
				data, readErr := os.ReadFile(filepath.Join(root, "go-installed"))
				assert.NoError(t, readErr)
				assert.Equal(t, "go.abhg.dev/stitchmd@v0.9.0\n", string(data))
			} else {
				assert.NoFileExists(t, filepath.Join(root, "go-installed"))
			}
			assert.NoFileExists(t, filepath.Join(root, "render-called"))
		})
	}
}

// TestReleaseSnapshotKeepsSetupPromptVisible exercises the interactive runner
// with a child awaiting consent. Spinner carriage returns must not erase it.
func TestReleaseSnapshotKeepsSetupPromptVisible(t *testing.T) {
	root := scriptFixture(t, "scripts/_100_test_common.sh", "scripts/_110_test_runner.sh")
	writeFixture(t, root, "scripts/_610_test_goreleaser_snapshot.sh", "#!/bin/sh\nprintf 'Install fixture? [y/N] '\nsleep 1\nIFS= read -r answer\nprintf 'Received: %s\\n' \"$answer\"\n")
	out, err := runFixture(t, root, `printf 'yes\n' | {
source scripts/_110_test_runner.sh
SUMMARY_LOG="$LOG_DIR/testAll_summary.log"
TEST_ALL_INTERACTIVE=1
TEST_ALL_STEP_NUMBER=1 TEST_ALL_STEP_COUNT=1 TEST_ALL_STEP_END_TENTHS=1000
run_step _610_test_goreleaser_snapshot.sh
}`, nil)
	assert.NoError(t, err, out)
	assert.Contains(t, out, "Install fixture? [y/N] Received: yes\n")
	assert.NotContains(t, out, "\r", "no spinner frame may overwrite the prompt")
	assert.Contains(t, out, "_610_test_goreleaser_snapshot.sh: PASS")
}

// TestSelectedReleaseNotes keeps beta-1 separate from beta-10 and rejects missing
// or empty descriptions before publishing a Git-generated list in their place.
func TestSelectedReleaseNotes(t *testing.T) {
	for _, tc := range []struct {
		name, tag, content string
		valid              bool
	}{
		{"exact_beta_and_tagged_doc_links", "v2.0.0-beta-1", "\ufeff# Changelog\n\n## v2.0.0-beta-10\n\nOther beta\n\n## v2.0.0-beta-1 (unreleased)\n\nHuman notes [Guide](docs/TriceUserManual.md#start).\n\n## v1.3.0\n\nOld notes\n", true},
		{"stable_description", "v2.0.0", "# Changelog\n\n## v2.0.0\n\nStable notes\n", true},
		{"empty_tag", "", "# Changelog\n", false},
		{"missing_version", "v2.0.0-beta-1", "# Changelog\n\n## v2.0.0-beta-10\n\nOther beta\n", false},
		{"empty_description", "v2.0.0-beta-1", "# Changelog\n\n## v2.0.0-beta-1\n\n## v1.3.0\n\nOld notes\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "CHANGELOG.md", tc.content)
			out, err := runFixture(t, root, workflowShellStep(t, "goreleaser.yml", "Prepare selected release notes"), map[string]string{
				"RELEASE_TAG": tc.tag, "GITHUB_REPOSITORY": "fixture/trice", "GITHUB_SERVER_URL": "https://github.example",
			})
			if tc.valid {
				assert.NoError(t, err, out)
				notes, readErr := os.ReadFile(filepath.Join(root, "temp", "release-notes.md"))
				assert.NoError(t, readErr)
				assert.True(t, strings.HasPrefix(string(notes), "## "+tc.tag+"\n\n"))
				assert.NotContains(t, string(notes), "unreleased")
				assert.NotContains(t, string(notes), "Old notes")
				assert.NotContains(t, string(notes), "Other beta")
				if tc.tag == "v2.0.0-beta-1" {
					assert.Contains(t, string(notes), "https://github.example/fixture/trice/blob/v2.0.0-beta-1/docs/TriceUserManual.md#start")
				}
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "::error::")
				assert.NoFileExists(t, filepath.Join(root, "temp", "release-notes.md"))
			}
		})
	}
}

// TestReleaseCandidateNotes selects the real changelog through the production
// workflow step. Stable notes link to the feature and migration guides instead
// of repeating them. Historical beta notes stay separate, and a different tag
// spelling must never act as an alias.
func TestReleaseCandidateNotes(t *testing.T) {
	changelog, err := os.ReadFile(filepath.Join("..", "CHANGELOG.md"))
	require.NoError(t, err)
	for _, tc := range []struct {
		tag, marker string
		valid       bool
	}{
		{"v2.0.0", "/docs/rm/feature_overview.md", true},
		{"v2.0.0-beta-4", "This fourth v2 beta", true},
		{"v2.0.0-beta-3", "This third v2 beta", true},
		{"v2.0.0-beta3", "", false},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "CHANGELOG.md", string(changelog))
			out, err := runFixture(t, root, workflowShellStep(t, "goreleaser.yml", "Prepare selected release notes"), map[string]string{
				"RELEASE_TAG": tc.tag, "GITHUB_REPOSITORY": "fixture/trice", "GITHUB_SERVER_URL": "https://github.example",
			})
			if !tc.valid {
				assert.Error(t, err, out)
				assert.Contains(t, out, "lacks a release-notes section for "+tc.tag)
				assert.NoFileExists(t, filepath.Join(root, "temp", "release-notes.md"))
				return
			}
			require.NoError(t, err, out)
			notes, err := os.ReadFile(filepath.Join(root, "temp", "release-notes.md"))
			require.NoError(t, err)
			assert.True(t, strings.HasPrefix(string(notes), "## "+tc.tag+"\n\n"))
			assert.Contains(t, string(notes), tc.marker)
			assert.NotContains(t, string(notes), "(unreleased)")
			assert.NotContains(t, string(notes), "\n## ", "only the selected release section belongs in the published notes")
			if tc.tag == "v2.0.0" {
				assert.NotContains(t, string(notes), "not implemented in this beta")
				assert.NotContains(t, string(notes), "This fourth v2 beta")
				assert.NotContains(t, string(notes), "This third v2 beta")
				assert.Contains(t, string(notes), "https://github.example/fixture/trice/blob/v2.0.0/docs/rm/feature_overview.md")
				assert.Contains(t, string(notes), "https://github.example/fixture/trice/blob/v2.0.0/docs/rm/id_management.md#migrating-1x-scripts-and-projects")
			}
		})
	}
}

// TestReleasePublicationPolicy locks the documented GoReleaser auto policies:
// prerelease tags stay off the stable tap, while plain versions publish there.
// No release or tap write is performed by these configuration assertions.
func TestReleasePublicationPolicy(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", ".goreleaser.yaml"))
	require.NoError(t, err)
	var configuration struct {
		Release struct {
			Prerelease string `yaml:"prerelease"`
		} `yaml:"release"`
		HomebrewCasks []struct {
			Name       string `yaml:"name"`
			SkipUpload string `yaml:"skip_upload"`
		} `yaml:"homebrew_casks"`
	}
	require.NoError(t, yaml.Unmarshal(data, &configuration))
	assert.Equal(t, "auto", configuration.Release.Prerelease, "beta/RC tags are prereleases; v2.0.0 is stable")
	require.NotEmpty(t, configuration.HomebrewCasks)
	for _, cask := range configuration.HomebrewCasks {
		assert.Equal(t, "auto", cask.SkipUpload, "%s must publish only stable tags to the tap", cask.Name)
	}
}

// booleanText keeps API fixtures valid JSON rather than shell-specific booleans.
func booleanText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

// TestReleaseTagCheckout rejects a missing ref or a different checked-out commit.
// Only the Git identity is doubled; the production guard runs unchanged.
func TestReleaseTagCheckout(t *testing.T) {
	for _, tc := range []struct {
		name, tag, head string
		missing         bool
	}{
		{"matching_beta_commit", "v2.0.0-beta-1", "candidate", false},
		{"matching_stable_commit", "v2.0.0", "candidate", false},
		{"wrong_commit", "v2.0.0-beta-1", "older", false},
		{"missing_tag", "v2.0.0-beta-1", "candidate", true},
		{"empty_tag", "", "candidate", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "bin/git", `#!/bin/sh
set -eu
case "$1" in
  check-ref-format) [ "$2" != refs/tags/ ] ;;
  rev-parse)
    if [ "$2" = HEAD ]; then printf '%s\n' "$CHECKOUT_COMMIT"; exit 0; fi
    [ "$3" = "refs/tags/$RELEASE_TAG^{commit}" ] || exit 97
    [ "$MISSING_TAG" = false ] || exit 23
    echo candidate
    ;;
  *) exit 98 ;;
esac
`)
			out, err := runFixture(t, root, workflowShellStep(t, "goreleaser.yml", "Verify requested release tag"), map[string]string{
				"RELEASE_TAG": tc.tag, "CHECKOUT_COMMIT": tc.head, "MISSING_TAG": booleanText(tc.missing),
			})
			if tc.tag != "" && tc.head == "candidate" && !tc.missing {
				assert.NoError(t, err, out)
				assert.Contains(t, out, "Building release tag "+tc.tag+" at candidate")
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "::error::")
				assert.NotContains(t, out, "Building release tag")
			}
		})
	}
}

// TestReleaseWorkflowBindings checks platform-side invariants that shell tests
// cannot execute: required inputs, exact checkout/version binding and beta gating.
func TestReleaseWorkflowBindings(t *testing.T) {
	for _, name := range []string{"goreleaser.yml", "release-audit.yml"} {
		data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", name))
		assert.NoError(t, err)
		var workflow struct {
			On map[string]struct {
				Inputs map[string]struct {
					Required bool
					Type     string
				}
			}
			Jobs map[string]struct {
				If    string
				Steps []struct {
					Uses string
					With map[string]string
					Env  map[string]string
				}
			}
		}
		assert.NoError(t, yaml.Unmarshal(data, &workflow))
		input := workflow.On["workflow_dispatch"].Inputs["tag"]
		assert.True(t, input.Required, name)
		assert.Equal(t, "string", input.Type, name)
		if name == "goreleaser.yml" {
			for _, step := range workflow.Jobs["goreleaser"].Steps {
				if strings.HasPrefix(step.Uses, "actions/checkout@") {
					assert.Equal(t, "refs/tags/${{ inputs.tag }}", step.With["ref"])
				}
				if strings.HasPrefix(step.Uses, "goreleaser/goreleaser-action@") {
					assert.Equal(t, "${{ inputs.tag }}", step.Env["GORELEASER_CURRENT_TAG"])
				}
			}
		} else {
			assert.Equal(t, "needs.download-release-assets.outputs.prerelease == 'false'", workflow.Jobs["audit-homebrew"].If)
			for _, job := range []string{"audit-linux", "audit-macos", "audit-windows", "audit-target-sources"} {
				for _, step := range workflow.Jobs[job].Steps {
					if strings.HasPrefix(step.Uses, "actions/checkout@") {
						assert.Equal(t, "refs/tags/${{ needs.download-release-assets.outputs.tag }}", step.With["ref"], job)
					}
				}
			}
		}
	}
}

// TestIntelLLVMWorkflowPreparation exercises the actual CI shell block without
// network access. Tool doubles expose cold/warm, damaged-cache and failure paths.
func TestIntelLLVMWorkflowPreparation(t *testing.T) {
	for _, scenario := range []string{"cold", "warm", "partial_environment", "damaged_bootstrap", "download_failure", "bad_download", "extractor_failure", "wrong_installer", "installer_failure", "wrong_version", "version_suffix", "version_prefix", "missing_companion", "missing_resource"} {
		t.Run(scenario, func(t *testing.T) {
			root := scriptFixture(t, "scripts/clang-intel-macos.lock")
			// Hashing and extraction are isolated; native package validation is a
			// separate diagnostic and never downloads from inside these fixtures.
			archive := "verified fixture archive\n"
			writeFixture(t, root, "download/archive", archive)
			writeFixture(t, root, "scripts/test-tools.env", fmt.Sprintf("TRICE_CLANG_DARWIN_AMD64_VERSION=23.1.4\nTRICE_TOOL_MICROMAMBA_VERSION=2.10.0\nTRICE_TOOL_MICROMAMBA_SHA_DARWIN_AMD64=%x\nTRICE_TOOL_MICROMAMBA_URL_DARWIN_AMD64=https://fixture.invalid/micromamba.tar.bz2\n", sha256.Sum256([]byte(archive))))
			writeFixture(t, root, "bin/curl", `#!/bin/sh
set -eu
printf 'download\n' >> calls
[ "$SCENARIO" != download_failure ] || exit 38
while [ "$1" != -o ]; do shift; done
if [ "$SCENARIO" = bad_download ]; then printf 'damaged bytes\n' > "$2"; else cp download/archive "$2"; fi
`)
			writeFixture(t, root, "bin/shasum", `#!/bin/sh
set -eu
[ "$*" = '-a 256 -c -' ] || exit 90
read -r digest archive
[ "${#digest}" -eq 64 ] || exit 91
cmp -s download/archive "$archive"
`)
			writeFixture(t, root, "bin/tar", `#!/bin/sh
set -eu
[ "$1" = -xf ] && [ "$3" = -C ] && [ "$5" = bin/micromamba ] || exit 92
[ "$SCENARIO" != extractor_failure ] || exit 35
mkdir -p "$4/bin"
cp bin/installer-fixture "$4/bin/micromamba"
`)
			writeFixture(t, root, "bin/installer-fixture", `#!/bin/sh
set -eu
if [ "$1" = --version ]; then
  if [ "$SCENARIO" = wrong_installer ]; then echo 2.9.0; else echo 2.10.0; fi
  exit 0
fi
printf 'install\n' >> calls
[ "$1" = --no-rc ] && [ "$2" = --no-env ] && [ "$3" = create ] || exit 93
prefix='' lock=''
while [ "$#" -gt 0 ]; do
  case "$1" in --prefix) prefix="$2"; shift ;; --file) lock="$2"; shift ;; esac
  shift
done
[ "$lock" = scripts/clang-intel-macos.lock ] && grep -q '^@EXPLICIT$' "$lock" || exit 94
[ ! -e "$prefix/interrupted" ] || exit 95
[ "$SCENARIO" != installer_failure ] || exit 37
mkdir -p "$prefix/bin" "$prefix/lib/clang/23/include"
if [ "$SCENARIO" != missing_resource ]; then touch "$prefix/lib/clang/23/include/stddef.h"; fi
for tool in clang clang++ clangd; do cp bin/compiler-fixture "$prefix/bin/$tool"; done
if [ "$SCENARIO" = missing_companion ]; then rm "$prefix/bin/clangd"; fi
`)
			writeFixture(t, root, "bin/compiler-fixture", `#!/bin/sh
set -eu
case "$1" in
  --version)
    # Near matches must not satisfy the exact shared compiler pin.
    case "$SCENARIO:${0##*/}" in
      wrong_version:clangd) echo 'clangd version 23x1x4' ;;
      version_suffix:clangd) echo 'clangd version 23.1.40' ;;
      version_prefix:clangd) echo 'clangd version 123.1.4' ;;
      *) echo 'clang version 23.1.4' ;;
    esac
    ;;
  -print-resource-dir) printf '%s/temp/tools/clang-intel/env/lib/clang/23\n' "$PWD" ;;
  *) exit 96 ;;
esac
`)
			cached := "temp/tools/clang-intel/bootstrap/micromamba.tar.bz2"
			if scenario == "warm" || scenario == "partial_environment" {
				writeFixture(t, root, cached, archive)
			}
			if scenario == "damaged_bootstrap" {
				writeFixture(t, root, cached, "incomplete download\n")
			}
			if scenario == "partial_environment" {
				writeFixture(t, root, "temp/tools/clang-intel/env/interrupted", "partial installation\n")
			}
			command := workflowShellStep(t, "native-tests-reusable.yml", "Prepare prebuilt LLVM on Intel macOS") + "\n[ \"$(cat \"$GITHUB_PATH\")\" = \"$PWD/temp/tools/clang-intel/bin\" ]\n"
			out, err := runFixture(t, root, command, map[string]string{"SCENARIO": scenario, "GITHUB_PATH": "selected-path"})
			success := scenario == "cold" || scenario == "warm" || scenario == "partial_environment" || scenario == "damaged_bootstrap"
			if success {
				require.NoError(t, err, out)
				selected, err := os.ReadFile(filepath.Join(root, "selected-path"))
				require.NoError(t, err)
				assert.True(t, strings.HasSuffix(string(selected), "/temp/tools/clang-intel/bin\n"), "the selected prefix belongs to this fixture: %s", selected)
				frontends, err := os.ReadDir(filepath.Join(root, "temp/tools/clang-intel/bin"))
				require.NoError(t, err)
				assert.Len(t, frontends, 3, "dependency utilities must not override GCC, formatters or system tools")
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "::error::Intel LLVM preparation")
				assert.NoFileExists(t, filepath.Join(root, "selected-path"), "an incomplete compiler must never reach the test plan")
			}
			calls, err := os.ReadFile(filepath.Join(root, "calls"))
			require.NoError(t, err)
			assert.Equal(t, scenario != "warm" && scenario != "partial_environment", strings.Contains(string(calls), "download\n"))
			install := scenario != "download_failure" && scenario != "bad_download" && scenario != "extractor_failure" && scenario != "wrong_installer"
			assert.Equal(t, install, strings.Contains(string(calls), "install\n"), "unverified or incompatible installer bytes cannot install packages")
		})
	}
}

// TestIntelLLVMLockAndWorkflowBindings keeps the complete explicit package lock
// tied to the native Intel job, shared compiler pin and restored package cache.
func TestIntelLLVMLockAndWorkflowBindings(t *testing.T) {
	manifest, err := os.ReadFile("test-tools.env")
	require.NoError(t, err)
	version := regexp.MustCompile(`(?m)^TRICE_CLANG_DARWIN_AMD64_VERSION=(\S+)$`).FindSubmatch(manifest)
	require.Len(t, version, 2)
	data, err := os.ReadFile("clang-intel-macos.lock")
	require.NoError(t, err)
	packages := 0
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") || line == "@EXPLICIT" {
			continue
		}
		assert.Regexp(t, `^https://conda\.anaconda\.org/conda-forge/(osx-64|noarch)/[^/]+\.conda#[a-f0-9]{64}$`, line)
		packages++
	}
	assert.Greater(t, packages, 3, "the lock includes runtime dependencies as well as compiler frontends")
	for _, name := range []string{"clang-23", "clangxx", "clang-tools"} {
		assert.Contains(t, string(data), "/"+name+"-"+string(version[1])+"-", name)
	}
	workflow, err := os.ReadFile("../.github/workflows/native-tests-reusable.yml")
	require.NoError(t, err)
	var parsed struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, If string
				With     map[string]string
			}
		}
	}
	require.NoError(t, yaml.Unmarshal(workflow, &parsed))
	prepared := false
	for _, step := range parsed.Jobs["native"].Steps {
		if step.Name == "Restore verified project tools" {
			assert.Contains(t, step.With["key"], "'scripts/clang-intel-macos.lock'")
		}
		if step.Name == "Prepare prebuilt LLVM on Intel macOS" {
			assert.Equal(t, "${{ runner.os == 'macOS' && runner.arch == 'X64' }}", step.If)
			prepared = true
		}
		if step.Name == "Run the native shared test plan" {
			assert.True(t, prepared, "prepare Intel binaries before any suite source-build fallback can run")
			return
		}
	}
	t.Fatal("native test step is missing")
}

// TestNativeWorkflowBudgets reserves hosted-runner time for the two slow full
// plans without increasing the quick, Linux or ARM macOS job budgets.
func TestNativeWorkflowBudgets(t *testing.T) {
	node, err := exec.LookPath("node")
	require.NoError(t, err, "Node.js is an existing prerequisite of the native test plan")
	data, err := os.ReadFile("../.github/workflows/native-tests-reusable.yml")
	require.NoError(t, err)
	// Read the actual job setting so a literal budget is tested too; changing
	// every runner to 360 must still fail the quick and other-platform cases.
	var workflow struct {
		Jobs map[string]struct {
			Timeout string `yaml:"timeout-minutes"`
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))
	expression := strings.TrimSpace(workflow.Jobs["native"].Timeout)
	expression = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(expression, "${{"), "}}"))
	require.NotEmpty(t, expression)
	for _, tc := range []struct {
		name, runner, selection string
		minutes                 int
	}{
		{"Windows_full", "windows-2025", "full", 360},
		{"Intel_macOS_full", "macos-15-intel", "full", 360},
		{"Linux_full", "ubuntu-24.04", "full", 180},
		{"ARM_macOS_full", "macos-26", "full", 180},
		{"Windows_quick", "windows-2025", "quick", 180},
		{"Intel_macOS_quick", "macos-15-intel", "quick", 180},
		{"Linux_quick", "ubuntu-24.04", "quick", 180},
		{"ARM_macOS_quick", "macos-26", "quick", 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// For these canonical string inputs, equality and numeric boolean
			// short-circuiting have the same semantics in JavaScript and Actions.
			command := exec.Command(node, "-e", `
const vm = require('node:vm');
const inputs = {runner: process.argv[2], selection: process.argv[3]};
const minutes = vm.runInNewContext(process.argv[1], {inputs}, {timeout: 1000});
process.stdout.write(String(minutes));
`, expression, tc.runner, tc.selection)
			out, err := command.CombinedOutput()
			require.NoError(t, err, string(out))
			assert.Equal(t, fmt.Sprint(tc.minutes), string(out), "job budget for %s / %s", tc.runner, tc.selection)
		})
	}
}

// TestNativeWorkflowPreparesEPUBConverter checks that the real shared pin is
// exported to the converter setup before the strict native test audit runs.
func TestNativeWorkflowPreparesEPUBConverter(t *testing.T) {
	root := scriptFixture(t)
	out, err := runFixture(t, root, workflowShellStep(t, "native-tests-reusable.yml", "Read the shared tool versions")+"\ncat versions", map[string]string{"GITHUB_OUTPUT": "versions"})
	require.NoError(t, err, out)
	assert.Contains(t, out, "pandoc=3.8.3\n")
	data, err := os.ReadFile("../.github/workflows/native-tests-reusable.yml")
	require.NoError(t, err)
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, Uses string
				With       map[string]string
			}
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))
	prepared := false
	for _, step := range workflow.Jobs["native"].Steps {
		if step.Uses == "r-lib/actions/setup-pandoc@v2" {
			assert.Equal(t, "${{ steps.versions.outputs.pandoc }}", step.With["pandoc-version"])
			prepared = true
		}
		if step.Name == "Run the native shared test plan" {
			assert.True(t, prepared, "the required EPUB converter must be installed before tests")
			return
		}
	}
	t.Fatal("native test step is missing")
}

// TestNativeWorkflowPreparesWindowsUnzip exercises the hosted prerequisite
// check without using the local unzip, Chocolatey installation or network.
func TestNativeWorkflowPreparesWindowsUnzip(t *testing.T) {
	prepare := workflowShellStep(t, "native-tests-reusable.yml", "Prepare native system prerequisites")
	testWindowsUnzipPreparation(t, prepare, true)
}

// TestScriptWorkflowPreparesWindowsUnzip keeps the real EPUB and tool-plan
// tests independent of runner images that no longer supply Info-ZIP.
func TestScriptWorkflowPreparesWindowsUnzip(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/script-portability.yml")
	require.NoError(t, err)
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, If, Run string
			}
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))
	// Provision only Windows, before any script tests can depend on unzip.
	prepared := false
	for _, step := range workflow.Jobs["scripts"].Steps {
		if step.Name == "Prepare Windows unzip" {
			assert.Equal(t, "${{ runner.os == 'Windows' }}", step.If)
			testWindowsUnzipPreparation(t, step.Run, false)
			prepared = true
		}
		if step.Name == "Test scripts on the native OS" {
			require.True(t, prepared, "prepare Windows unzip before running the script tests")
			return
		}
	}
	t.Fatal("script test step is missing")
}

// TestWindowsArchiveWorkflowsPrepareUnzip verifies that both archive jobs
// supply unzip before Node opens the target-source archive.
func TestWindowsArchiveWorkflowsPrepareUnzip(t *testing.T) {
	for _, entry := range []struct{ file, job string }{
		{"install-checks.yml", "install-check-windows"},
		{"release-audit.yml", "audit-windows"},
	} {
		t.Run(entry.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", entry.file))
			require.NoError(t, err)
			var workflow struct {
				Jobs map[string]struct {
					Steps []struct{ Name, Run string }
				}
			}
			require.NoError(t, yaml.Unmarshal(data, &workflow))
			var prepare string
			for _, step := range workflow.Jobs[entry.job].Steps {
				if step.Name == "Prepare Windows unzip" {
					prepare = step.Run
				}
				if strings.Contains(step.Run, "_615_verify_release_features.cjs") {
					require.NotEmpty(t, prepare, "prepare unzip before running the release feature checker")
					assert.Contains(t, prepare, "spawnSync('unzip', ['-v']")
					testWindowsUnzipPreparation(t, prepare, false)
					return
				}
			}
			t.Fatal("Windows release feature check is missing")
		})
	}
}

// testWindowsUnzipPreparation exercises the prerequisite behavior without
// installing tools or using the host's unzip command.
func testWindowsUnzipPreparation(t *testing.T, prepare string, wantMake bool) {
	t.Helper()
	for _, tc := range []struct {
		name, state, failure string
		installs             bool
	}{
		{name: "reuse_available_unzip", state: "ready"},
		{name: "available_command_fails", state: "broken", failure: "unzip is unavailable on Git Bash PATH"},
		{name: "install_missing_unzip", state: "missing", installs: true},
		{name: "package_install_fails", state: "install-fails", installs: true, failure: "Chocolatey could not install unzip"},
		{name: "installed_command_is_unavailable", state: "still-missing", installs: true, failure: "unzip is unavailable on Git Bash PATH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Functions override command lookup consistently on all test hosts.
			const fixture = `
make() { printf 'make %s\n' "$*"; }
command() {
  if [ "$*" != '-v unzip' ]; then printf 'unexpected probe: %s\n' "$*" >&2; return 100; fi
  [ "$FIXTURE_UNZIP_STATE" = ready ] || [ "$FIXTURE_UNZIP_STATE" = broken ]
}
choco() {
  printf 'choco %s\n' "$*"
  case "$FIXTURE_UNZIP_STATE" in
    missing) FIXTURE_UNZIP_STATE=ready ;;
    still-missing) ;;
    install-fails) printf 'fixture package installation failed\n' >&2; return 73 ;;
    *) printf 'unexpected choco state: %s\n' "$FIXTURE_UNZIP_STATE" >&2; return 74 ;;
  esac
}
unzip() {
  printf 'unzip %s\n' "$*"
  [ "$*" = -v ] && [ "$FIXTURE_UNZIP_STATE" = ready ]
}
node() {
  case "$1:$2" in
    -e:*"spawnSync('unzip', ['-v']"*) unzip -v ;;
    *) printf 'unexpected Node probe: %s\n' "$*" >&2; return 75 ;;
  esac
}
`
			out, err := runFixture(t, t.TempDir(), fixture+prepare, map[string]string{
				"RUNNER_OS": "Windows", "FIXTURE_UNZIP_STATE": tc.state,
			})
			if wantMake {
				assert.Contains(t, out, "make --version")
			}
			if tc.installs {
				assert.Contains(t, out, "choco install unzip --version=6.0.0.20250209 --yes --no-progress")
			} else {
				assert.NotContains(t, out, "choco install")
			}
			if tc.failure == "" {
				assert.NoError(t, err, out)
				assert.Contains(t, out, "unzip -v")
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, tc.failure)
			}
		})
	}
}

// TestNativeWorkflowPreparesToolchainSpace covers both shared CI entry points
// with doubles. No host SDK or real sudo is ever touched.
func TestNativeWorkflowPreparesToolchainSpace(t *testing.T) {
	for _, workflow := range []struct{ file, job string }{
		{"native-tests-reusable.yml", "native"},
		{"trice_lib_reusable.yml", "build"},
	} {
		t.Run(workflow.file, func(t *testing.T) {
			checkWorkflowToolchainSpace(t, workflow.file, workflow.job)
		})
	}
}

// checkWorkflowToolchainSpace verifies that hosted SDK cleanup precedes cache
// restoration or tool installation and that failures stop the preparation body.
func checkWorkflowToolchainSpace(t *testing.T, workflowFile, job string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", workflowFile))
	if !assert.NoError(t, err) {
		return
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, If, Uses, Run string
			}
		}
	}
	if !assert.NoError(t, yaml.Unmarshal(data, &workflow)) {
		return
	}
	// Space must be available before a large tool cache is restored or expanded.
	cleanupIndex, preparationIndex := -1, -1
	cleanupBody := ""
	for i, step := range workflow.Jobs[job].Steps {
		if step.Name == "Free space for pinned Linux toolchains" {
			cleanupIndex, cleanupBody = i, step.Run
			assert.Equal(t, "${{ runner.os == 'Linux' && runner.environment == 'github-hosted' }}", step.If,
				"cleanup must never affect macOS, Windows or self-hosted machines")
		}
		if preparationIndex < 0 && (strings.HasPrefix(step.Uses, "actions/cache@") || step.Name == "Install toolchains and build tools") {
			preparationIndex = i
		}
	}
	if !assert.GreaterOrEqual(t, cleanupIndex, 0) || !assert.NotEmpty(t, cleanupBody) || !assert.Greater(t, preparationIndex, cleanupIndex) {
		return
	}
	for _, failed := range []bool{false, true} {
		name := "SDK_cleanup_succeeds"
		if failed {
			name = "SDK_cleanup_failure_stops_preparation"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFixture(t, root, "bin/df", "#!/bin/sh\necho measured >> df.calls\n")
			writeFixture(t, root, "bin/sudo", `#!/bin/sh
printf '%s\n' "$*" >> sudo.calls
[ "$FIXTURE_REMOVE_FAILURE" != true ] || exit 73
`)
			failure := "false"
			if failed {
				failure = "true"
			}
			out, runErr := runFixture(t, root, cleanupBody, map[string]string{"FIXTURE_REMOVE_FAILURE": failure})
			assert.Equal(t, failed, runErr != nil, out)
			calls, readErr := os.ReadFile(filepath.Join(root, "sudo.calls"))
			assert.NoError(t, readErr)
			assert.Equal(t, "rm -rf -- /usr/local/lib/android /usr/share/dotnet\n", string(calls))
			measurements, readErr := os.ReadFile(filepath.Join(root, "df.calls"))
			assert.NoError(t, readErr)
			if failed {
				assert.Equal(t, "measured\n", string(measurements))
				assert.Contains(t, out, "::error::Cannot free toolchain space:")
			} else {
				assert.Equal(t, "measured\nmeasured\n", string(measurements))
			}
		})
	}
}

// TestLibraryWorkflowRetainsPreparationLogs keeps failed setup diagnosable even
// before compiler artifacts exist or when their optional upload is disabled.
func TestLibraryWorkflowRetainsPreparationLogs(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", "trice_lib_reusable.yml"))
	if !assert.NoError(t, err) {
		t.FailNow()
	}
	var workflow struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, If, Uses string
				With           map[string]string
			}
		}
	}
	if !assert.NoError(t, yaml.Unmarshal(data, &workflow)) {
		t.FailNow()
	}
	found := false
	for _, step := range workflow.Jobs["build"].Steps {
		if step.Name == "Upload test logs" {
			found = true
			assert.Equal(t, "${{ always() }}", step.If)
			assert.Equal(t, "actions/upload-artifact@v7", step.Uses)
			assert.Equal(t, "temp/log/", step.With["path"])
			assert.Equal(t, "trice-lib-test-logs", step.With["name"])
		}
	}
	assert.True(t, found, "the reusable Library job must retain preparation logs")
}

// TestLibraryWorkflowTriggers protects the pre-merge matrix, check identity
// and full post-merge sweep. Feature branch pushes stay outside both workflows.
func TestLibraryWorkflowTriggers(t *testing.T) {
	for _, tc := range []struct {
		filename, event, workflowName, jobName, selection string
	}{
		{"trice_lib_ci.yml", "pull_request", "TRICE Library CI (Nightly Quick)", "Heavy CI (quick)", "${{ github.event_name == 'pull_request' && 'full' || 'quick' }}"},
		{"trice_lib_ci_full.yml", "push", "TRICE Library CI (Nightly Full)", "Heavy CI (full)", "full"},
	} {
		t.Run(tc.filename, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", tc.filename))
			require.NoError(t, err)
			var workflow struct {
				Name string
				On   map[string]struct {
					Branches, Paths, Types []string
					PathsIgnore            []string `yaml:"paths-ignore"`
				}
				Jobs map[string]struct {
					Name, If, Needs, Uses string
					With                  map[string]interface{}
				}
			}
			require.NoError(t, yaml.Unmarshal(data, &workflow))
			assert.Len(t, workflow.On, 2)
			assert.Contains(t, workflow.On, "workflow_dispatch")
			trigger := workflow.On[tc.event]
			assert.Equal(t, []string{"main"}, trigger.Branches)
			assert.Empty(t, trigger.Types, "keep synchronization and default PR activities")
			assert.Empty(t, trigger.Paths)
			assert.Empty(t, trigger.PathsIgnore)
			assert.Equal(t, tc.workflowName, workflow.Name)
			assert.Len(t, workflow.Jobs, 1, "the only job is the reusable build")
			build := workflow.Jobs["heavy_ci"]
			assert.Equal(t, tc.jobName, build.Name)
			assert.Empty(t, build.Needs)
			assert.Empty(t, build.If)
			assert.Equal(t, "./.github/workflows/trice_lib_reusable.yml", build.Uses)
			assert.Equal(t, tc.selection, build.With["configs_mode"])
			for _, enabled := range []string{"toolchain_gcc_trice_on", "toolchain_gcc_trice_off", "toolchain_clang", "upload_artifacts"} {
				assert.Equal(t, true, build.With[enabled], enabled)
			}
			if tc.event == "pull_request" {
				assert.Equal(t, 0, build.With["configs_start"])
				assert.Equal(t, 10, build.With["configs_end"])
			}
		})
	}
}

// TestNativeWorkflowTriggers exercises the actual selection and Intel guard
// for every supported event, including an omitted dispatch input.
func TestNativeWorkflowTriggers(t *testing.T) {
	node, err := exec.LookPath("node")
	require.NoError(t, err, "Node.js is an existing prerequisite of the native test plan")
	data, err := os.ReadFile("../.github/workflows/native-tests.yml")
	require.NoError(t, err)
	var workflow struct {
		On map[string]struct {
			Branches []string
			Inputs   map[string]struct {
				Default string
				Options []string
			}
		}
		Jobs map[string]struct {
			If, Name, Uses string
			Strategy       struct {
				Matrix struct{ OS []string }
			}
			With map[string]string
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))
	assert.Len(t, workflow.On, 3)
	assert.Equal(t, []string{"main"}, workflow.On["pull_request"].Branches)
	assert.Equal(t, []string{"main"}, workflow.On["push"].Branches)
	dispatch := workflow.On["workflow_dispatch"].Inputs["selection"]
	assert.Equal(t, "full", dispatch.Default)
	assert.ElementsMatch(t, []string{"full", "quick"}, dispatch.Options)
	native, intel := workflow.Jobs["native"], workflow.Jobs["macos-intel"]
	assert.Equal(t, "Native (${{ matrix.os }})", native.Name)
	assert.Equal(t, "Native macOS Intel", intel.Name)
	assert.Equal(t, "./.github/workflows/native-tests-reusable.yml", native.Uses)
	assert.Equal(t, native.Uses, intel.Uses)
	assert.Equal(t, []string{"ubuntu-24.04", "windows-2025", "macos-26"}, native.Strategy.Matrix.OS)
	assert.Equal(t, map[string]string{"runner": "macos-15-intel", "selection": "full", "race": "true"}, intel.With)
	for _, tc := range []struct {
		name, event, input, want string
	}{
		{"pull_request", "pull_request", "", "quick,false,false"},
		{"main_push", "push", "", "full,true,true"},
		{"manual_quick", "workflow_dispatch", "quick", "quick,false,false"},
		{"manual_full", "workflow_dispatch", "full", "full,true,true"},
		{"manual_default", "workflow_dispatch", "", "full,true,true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// These canonical string inputs and short-circuit operators have
			// the same semantics in JavaScript and Actions.
			command := exec.Command(node, "-e", `
const vm = require('node:vm');
const [event, selection, ...expressions] = process.argv.slice(1);
const context = {github: {event_name: event}, inputs: {selection}};
const results = expressions.map(expression =>
  vm.runInNewContext(expression.trim().replace(/^\$\{\{|\}\}$/g, ''), context, {timeout: 1000}));
process.stdout.write(results.join(','));
`, tc.event, tc.input, native.With["selection"], native.With["race"], intel.If)
			out, err := command.CombinedOutput()
			require.NoError(t, err, string(out))
			assert.Equal(t, tc.want, string(out), "selection, race, Intel job")
		})
	}
}

// TestScriptPortabilityTriggers keeps branch pushes out of the script matrix:
// an open PR already runs it, so an any-branch push trigger would request every
// scarce macOS runner twice. Superseded runs must be cancelled for the same
// reason, while manual dispatches keep their own group and always finish.
func TestScriptPortabilityTriggers(t *testing.T) {
	data, err := os.ReadFile("../.github/workflows/script-portability.yml")
	require.NoError(t, err)
	var workflow struct {
		On          map[string]struct{ Branches []string }
		Concurrency struct {
			Group            string
			CancelInProgress string `yaml:"cancel-in-progress"`
		}
	}
	require.NoError(t, yaml.Unmarshal(data, &workflow))
	assert.Len(t, workflow.On, 3)
	assert.Equal(t, []string{"main"}, workflow.On["push"].Branches, "only main pushes run outside a PR")
	assert.Contains(t, workflow.On, "pull_request")
	assert.Empty(t, workflow.On["pull_request"].Branches, "PRs into any branch keep the full script matrix")
	assert.Contains(t, workflow.On, "workflow_dispatch")
	assert.Equal(t, "script-portability-${{ github.event_name }}-${{ github.event_name == 'workflow_dispatch' && github.run_id || github.ref }}", workflow.Concurrency.Group)
	assert.Equal(t, "${{ github.event_name != 'workflow_dispatch' }}", workflow.Concurrency.CancelInProgress)
}

// evalWorkflowExpressions evaluates GitHub Actions expressions in Node for the
// given PR author; an empty author models a push or dispatch without a PR.
// Optional chaining reproduces Actions' null result for a missing pull_request
// object instead of a JavaScript TypeError.
func evalWorkflowExpressions(t *testing.T, author string, expressions ...string) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	require.NoError(t, err, "Node.js is an existing prerequisite of the native test plan")
	args := append([]string{"-e", `
const vm = require('node:vm');
const [author, ...expressions] = process.argv.slice(1);
const event = author ? {pull_request: {user: {login: author}}} : {};
const results = expressions.map(expression => String(vm.runInNewContext(
  expression.trim().replace(/^\$\{\{|\}\}$/g, '').replaceAll('github.event.pull_request.user.login', 'github.event.pull_request?.user?.login'),
  {github: {event}}, {timeout: 1000})));
process.stdout.write(JSON.stringify(results));
`, author}, expressions...)
	out, err := exec.Command(node, args...).CombinedOutput()
	require.NoError(t, err, string(out))
	var results []string
	require.NoError(t, yaml.Unmarshal(out, &results), string(out))
	return results
}

// TestDependabotPRsSkipMacOSRunners checks that Dependabot PRs drop exactly the
// macOS matrix entries and the native macOS archive job, while human PRs and
// pushes keep every platform. Dependabot only changes dependency pins, and
// macOS runner capacity is the usual cause of jobs that never start.
func TestDependabotPRsSkipMacOSRunners(t *testing.T) {
	type matrixJob struct {
		If       string
		Strategy struct {
			Matrix struct {
				OS      []string
				Exclude []struct{ OS string }
			}
		}
	}
	for _, tc := range []struct{ file, job, macOS string }{
		{"script-portability.yml", "scripts", "macos-latest"},
		{"native-tests.yml", "native", "macos-26"},
		{"install-checks.yml", "checkout-install", "macos-latest"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", tc.file))
			require.NoError(t, err)
			var workflow struct{ Jobs map[string]matrixJob }
			require.NoError(t, yaml.Unmarshal(data, &workflow))
			matrix := workflow.Jobs[tc.job].Strategy.Matrix
			require.Contains(t, matrix.OS, tc.macOS, "macOS stays in the matrix for all other events")
			require.Len(t, matrix.Exclude, 1)
			exclude := matrix.Exclude[0].OS
			for _, author := range []struct{ name, login, want string }{
				{"dependabot_pr", "dependabot[bot]", tc.macOS},
				{"human_pr", "rokath", ""},
				{"push_or_dispatch", "", ""},
			} {
				assert.Equal(t, []string{author.want}, evalWorkflowExpressions(t, author.login, exclude), author.name)
			}
		})
	}
	data, err := os.ReadFile("../.github/workflows/install-checks.yml")
	require.NoError(t, err)
	var installChecks struct{ Jobs map[string]matrixJob }
	require.NoError(t, yaml.Unmarshal(data, &installChecks))
	native := installChecks.Jobs["install-check-macos-native"].If
	assert.Equal(t, []string{"false"}, evalWorkflowExpressions(t, "dependabot[bot]", native))
	assert.Equal(t, []string{"true"}, evalWorkflowExpressions(t, "rokath", native))
	assert.Equal(t, []string{"true"}, evalWorkflowExpressions(t, "", native))
}

// TestInstallCheckMacOSAcceptsOnlyDependabotSkip runs the required aggregate
// step: a skipped native macOS check passes only for Dependabot PRs, and every
// failure or cancellation still fails the check.
func TestInstallCheckMacOSAcceptsOnlyDependabotSkip(t *testing.T) {
	step := workflowShellStep(t, "install-checks.yml", "Require both native macOS package checks")
	for _, tc := range []struct {
		name, result, dependabot string
		pass                     bool
	}{
		{"native_success", "success", "false", true},
		{"dependabot_skip", "skipped", "true", true},
		{"unexpected_skip", "skipped", "false", false},
		{"dependabot_failure", "failure", "true", false},
		{"dependabot_cancelled", "cancelled", "true", false},
		{"human_failure", "failure", "false", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := runFixture(t, t.TempDir(), step, map[string]string{"NATIVE_RESULT": tc.result, "DEPENDABOT_PR": tc.dependabot})
			if tc.pass {
				assert.NoError(t, err, out)
			} else {
				assert.Error(t, err, out)
				assert.Contains(t, out, "did not complete successfully: "+tc.result)
			}
		})
	}
}

// TestPeriodicWorkflowTriggers keeps scheduled coverage out of the acceptance
// path and checks that the maintenance canary remains monthly and manual.
func TestPeriodicWorkflowTriggers(t *testing.T) {
	for _, tc := range []struct {
		filename string
		events   []string
	}{
		{"coverage.yml", []string{"pull_request", "push", "workflow_dispatch"}},
		{"tool-compatibility.yml", []string{"schedule", "workflow_dispatch"}},
	} {
		t.Run(tc.filename, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", ".github", "workflows", tc.filename))
			require.NoError(t, err)
			var workflow struct{ On map[string]yaml.Node }
			require.NoError(t, yaml.Unmarshal(data, &workflow))
			assert.Len(t, workflow.On, len(tc.events))
			for _, event := range tc.events {
				assert.Contains(t, workflow.On, event)
			}
			if schedule, exists := workflow.On["schedule"]; exists {
				var entries []struct{ Cron string }
				require.NoError(t, schedule.Decode(&entries))
				require.Len(t, entries, 1)
				assert.Equal(t, "15 6 1 * *", entries[0].Cron)
			}
		})
	}
}

// TestReleaseFeatureOutputValidation tests malformed records, lost CE/stamps,
// stray stdout and changed/truncated notices independently of the real packages.
func TestReleaseFeatureOutputValidation(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("Node is required for the existing release environment")
	}
	helper, err := filepath.Abs("_615_verify_release_features.cjs")
	assert.NoError(t, err)
	root := t.TempDir()
	command := exec.Command(node, "-e", `
const assert = require('node:assert/strict');
const fs = require('node:fs');
const helper = require(process.argv[1]);
// The fixture represents all records emitted by the shipped PC tour.
const events = [
  {message:'PC feature tour starts\n',tag:'INFO'},
  {message:'Device pump A\n',fields:{device:'pump A'}},
  {message:'Phase 7\n',ts32:'0:00:00,100',fields:{phase:7}},
  {message:'Supply 3300 mV, cycle=7\n',fields:{voltage_mv:3300,cycle:7}},
  {message:'Retry 2\n',tag:'WARNING'},
  {message:'Humidity 55 percent\n',ts16:'7',fields:{humidity_pct:55}},
  {message:'Supply 3250 mV, cycle=11\n',ts32Delta:'0:00:00,025',fields:{voltage_mv:3250,cycle:11}},
  {message:'Raw register=0000002a\n'},
  {message:'A message without a tag\n',tag:'untagged'},
  {message:'41 00 ff ',tag:'RECEIVE'}
];
const encoded = data => data.map(event => JSON.stringify(event)).join('\n')+'\n';
helper.verifyEvents(encoded(events),'fixture');
const text = events.map(event => event.message.replace(/\n/g,'')).join('\n')+'\n';
helper.verifyReadable(text,'text','fixture');
assert.throws(() => helper.verifyReadable(text.replace('Device pump A','Device other'),'text','fixture'));
const kvLines = events.map(event => 'tag=INFO level=INFO message='+JSON.stringify(event.message));
kvLines[3] += ' field.voltage_mv=3300 field.cycle=7';
kvLines[6] += ' field.voltage_mv=3250 field.cycle=11';
const kv = kvLines.join('\n')+'\n';
helper.verifyReadable(kv,'kv','fixture');
assert.throws(() => helper.verifyReadable(kv.replace('field.cycle=11','field.other=11'),'kv','fixture'));
const diagnostic = [...kvLines]; diagnostic[0]='startup diagnostic';
assert.throws(() => helper.verifyReadable(diagnostic.join('\n'),'kv','fixture'));
for (const output of ['banner\n'+encoded(events), encoded(events)+'diagnostic\n', encoded(events.slice(1)), encoded([...events,events[0]]), '{}\n']) {
  assert.throws(() => helper.verifyEvents(output,'fixture'));
}
for (const mutate of [data => delete data[3].fields.cycle, data => data[6].fields.cycle=7, data => data[6].ts32Delta='0:00:00,000', data => data[1].fields.device='other', data => data[5].ts16='0']) {
  const changed = JSON.parse(JSON.stringify(events));
  mutate(changed);
  assert.throws(() => helper.verifyEvents(encoded(changed),'fixture'));
}
fs.writeFileSync('expected-license','full copyright and permission notice\n');
fs.writeFileSync('license','full copyright and permission notice\n');
helper.verifyLicense('license','expected-license');
fs.writeFileSync('license','full copyright\n');
assert.throws(() => helper.verifyLicense('license','expected-license'), /license content differs/);
assert.throws(() => helper.verifyLicense('absent','expected-license'), /missing or empty/);
assert.throws(() => helper.verifyFeatures('','archive.zip'), /missing unpacked/);
assert.throws(() => helper.verifyFeatures('tools',''), /missing target-source archive/);
const selected = helper.toolEnvironment('shipped-tools', {Path:'developer-tools',PATH:'other-tools',KEEP:'value'});
assert.equal(Object.keys(selected).filter(key => key.toLowerCase()==='path').length,1);
assert.equal(selected.Path,'shipped-tools'+require('node:path').delimiter+'developer-tools');
assert.equal(selected.KEEP,'value');
console.log('PASS: application records, CE/stamps, stdout separation and complete licenses checked');
`, helper)
	command.Dir = root
	out, err := command.CombinedOutput()
	assert.NoError(t, err, string(out))
	assert.Contains(t, string(out), "PASS:")
}
