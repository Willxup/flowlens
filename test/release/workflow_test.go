package release_test

import (
	"encoding/json"
	"go/version"
	"reflect"
	"strings"
	"testing"
)

func TestWorkflowsUseNode24ActionReleases(t *testing.T) {
	tests := []struct {
		name string
		path string
		want []string
	}{
		{
			name: "CI",
			path: ".github/workflows/ci.yml",
			want: []string{
				"actions/checkout@v5",
				"actions/setup-go@v6",
				"actions/setup-node@v5",
				"pnpm/action-setup@v5",
				"gitleaks/gitleaks-action@v3",
			},
		},
		{
			name: "release",
			path: ".github/workflows/release.yml",
			want: []string{
				"actions/checkout@v5",
				"docker/setup-buildx-action@v4",
				"docker/login-action@v4",
				"docker/metadata-action@v6",
				"docker/build-push-action@v7",
				"actions/upload-artifact@v6",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			contents := readRepositoryFile(t, test.path)
			if got := workflowActionReferences(contents); !reflect.DeepEqual(got, test.want) {
				t.Errorf("workflow action references = %#v, want Node.js 24 releases %#v", got, test.want)
			}
		})
	}
}

func TestGoSecurityBaseline(t *testing.T) {
	// The go directive is a security floor. Builds follow the current 1.26 patch.
	var minimum string
	for line := range strings.SplitSeq(readRepositoryFile(t, "go.mod"), "\n") {
		if value, ok := strings.CutPrefix(line, "go "); ok {
			minimum = "go" + strings.TrimSpace(value)
		}
		if strings.HasPrefix(line, "toolchain ") {
			t.Error("go.mod must not pin a toolchain")
		}
	}
	if version.Lang(minimum) != "go1.26" || version.Compare(minimum, "go1.26.10") < 0 {
		t.Errorf("go.mod minimum = %q, want Go 1.26.10 or newer in the 1.26 series", minimum)
	}
	if !hasLine(readRepositoryFile(t, "test/release/fixture/Dockerfile"), "FROM golang:1.26-alpine AS build") {
		t.Error("release fixture must follow Go 1.26 patches")
	}
}

func TestFrontendToolchainsWithoutLocalPins(t *testing.T) {
	var manifest struct {
		PackageManager string `json:"packageManager"`
		Engines        struct {
			Node string `json:"node"`
			PNPM string `json:"pnpm"`
		} `json:"engines"`
	}
	if err := json.Unmarshal([]byte(readRepositoryFile(t, "web/package.json")), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Engines.Node != ">=24.22.1" {
		t.Errorf("Node engine = %q, want minimum-only constraint >=24.22.1", manifest.Engines.Node)
	}
	if manifest.PackageManager != "" || manifest.Engines.PNPM != ">=11.9.0 <12" {
		t.Error("use engines.pnpm to allow updates within pnpm 11 without a packageManager pin")
	}
	if !hasLine(readRepositoryFile(t, "web/pnpm-workspace.yaml"), "engineStrict: true") {
		t.Error("pnpm must enforce the Node engine requirement during dependency installation")
	}
}

func workflowActionReferences(contents string) []string {
	var references []string
	for _, line := range strings.Split(contents, "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "- ")
		if reference, found := strings.CutPrefix(line, "uses: "); found {
			references = append(references, reference)
		}
	}
	return references
}

func TestCIWorkflowRunsProductAndReleaseChecksWithoutDeploymentPermissions(t *testing.T) {
	contents := readRepositoryFile(t, ".github/workflows/ci.yml")
	for _, value := range []string{
		"pull_request:",
		"branches: [main]",
		"go-version: \"1.26.x\"",
		"node-version: \"24.x\"",
		"version: \"11\"",
		"make check",
		"CGO_ENABLED=0",
		"go mod verify",
		"gitleaks/gitleaks-action",
	} {
		if !strings.Contains(contents, value) {
			t.Errorf("CI workflow missing %q", value)
		}
	}
	for _, step := range strings.Split(contents, "\n      - ") {
		if (strings.Contains(step, "uses: actions/setup-node@") || strings.Contains(step, "uses: actions/setup-go@")) && !strings.Contains(step, "check-latest: true") {
			t.Error("Go and Node.js setup must both check for the latest patch")
		}
		if strings.Contains(step, "uses: actions/setup-node@") && strings.Contains(step, "cache: false") {
			t.Error("setup-node cache input must be omitted or name npm, yarn, or pnpm")
		}
	}
	assertNoDeploymentPermissions(t, "CI", contents)
}

func TestReleaseWorkflowIsTagOnlyMultiArchitectureGHCRWithSBOM(t *testing.T) {
	contents := readRepositoryFile(t, ".github/workflows/release.yml")
	for _, value := range []string{
		"tags:",
		"- \"v*\"",
		"packages: write",
		"docker/metadata-action",
		"docker/setup-buildx-action",
		"docker/build-push-action",
		"ghcr.io/willxup/flowlens",
		"platforms: linux/amd64,linux/arm64",
		"pull: true",
		"push: true",
		"sbom: true",
		"provenance: false",
		"steps.build.outputs.digest",
		"actions/upload-artifact",
	} {
		if !strings.Contains(contents, value) {
			t.Errorf("release workflow missing %q", value)
		}
	}
	if strings.Contains(contents, "branches:") {
		t.Error("release workflow is branch-triggered")
	}
	assertNoDeploymentPermissions(t, "release", contents)
}

func TestReleaseWorkflowPublishesOriginalVersionTag(t *testing.T) {
	contents := readRepositoryFile(t, ".github/workflows/release.yml")
	if !strings.Contains(contents, "type=raw,value=${{ github.ref_name }}") {
		t.Error("release workflow must preserve the original v-prefixed Git tag")
	}
}

func assertNoDeploymentPermissions(t *testing.T, name, contents string) {
	t.Helper()
	for _, forbidden := range []string{"pages:", "deployments:", "id-token:"} {
		if strings.Contains(contents, forbidden) {
			t.Errorf("%s workflow requests %q", name, forbidden)
		}
	}
}
