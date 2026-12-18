package get

import (
	"strings"
)

func (t Tools) Len() int { return len(t) }

func (t Tools) Swap(i, j int) { t[i], t[j] = t[j], t[i] }

func (t Tools) Less(i, j int) bool {
	var ti = t[i]
	var tj = t[j]
	var tiNameLower = strings.ToLower(ti.Name)
	var tjNameLower = strings.ToLower(tj.Name)
	if tiNameLower == tjNameLower {
		return ti.Name < tj.Name
	}
	return tiNameLower < tjNameLower
}

type Tools []Tool

func MakeTools() Tools {
	tools := []Tool{}

	tools = append(tools,
		Tool{
			Owner:       "openfaas",
			Repo:        "faas-cli",
			Name:        "faas-cli",
			Description: "Official CLI for OpenFaaS.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}.exe
{{- else if eq .OS "darwin" -}}
  {{- if eq .Arch "arm64" -}}
{{.Name}}-darwin-arm64
  {{- else -}}
{{.Name}}-darwin
  {{- end -}}
{{- else if eq .Arch "armv6l" -}}
{{.Name}}-armhf
{{- else if eq .Arch "armv7l" -}}
{{.Name}}-armhf
{{- else if eq .Arch "aarch64" -}}
{{.Name}}-arm64
{{- else -}}
{{.Name}}
{{- end -}}`,
		},

		// opencode AI CLI
		Tool{
			Owner:       "anomalyco",
			Repo:        "opencode",
			Name:        "opencode",
			Description: "The opencode CLI for running AI agents and tools.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}-windows-x64.zip
{{- else if eq .OS "darwin" -}}
  {{- if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{.Name}}-darwin-arm64.zip
  {{- else -}}
{{.Name}}-darwin-x64.zip
  {{- end -}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
{{.Name}}-linux-arm64.tar.gz
{{- else -}}
{{.Name}}-linux-x64.tar.gz
{{- end -}}`,
		},
		// opencode AI CLI, installed under a separate name so it can
		// coexist with the "opencode" binary
		Tool{
			Owner:       "anomalyco",
			Repo:        "opencode",
			Name:        "opencode2",
			Description: "The opencode CLI for running AI agents and tools, installed as opencode2.",
			// The musl assets need a separate musl loader, so use the
			// glibc binaries on Linux to run on standard distributions.
			URLTemplate: `https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{ if HasPrefix .OS "ming" -}}
opencode-windows-x64.zip
{{- else if eq .OS "darwin" -}}
  {{- if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
opencode-darwin-arm64.zip
  {{- else -}}
opencode-darwin-x64.zip
  {{- end -}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
opencode-linux-arm64.tar.gz
{{- else -}}
opencode-linux-x64.tar.gz
{{- end -}}`,
			// the binary inside each archive is named "opencode",
			// it is installed under the tool name "opencode2"
			BinaryTemplate: `opencode`,
			// GitHub's /releases/latest points at the old v1.x line,
			// so resolve the 2.x version from the opencode update API
			VersionStrategy: OpenCodeStrategy,
		},
		Tool{
			Owner:          "nektos",
			Repo:           "act",
			Name:           "act",
			Description:    "Run GitHub Actions locally",
			BinaryTemplate: `{{.Name}}`,
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "darwin" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = "act_Darwin_x86_64.tar.gz"}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = "act_Darwin_arm64.tar.gz"}}
{{- else -}}
{{$fileName = "act-unsupported.tar.gz"}}
{{- end -}}
{{- else if eq .OS "linux" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = "act_Linux_x86_64.tar.gz"}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = "act_Linux_arm64.tar.gz"}}
{{- else if eq .Arch "armv7l" -}}
{{$fileName = "act_Linux_armv7.tar.gz"}}
{{- else -}}
{{$fileName = "act-unsupported.tar.gz"}}
{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = "act_Windows_x86_64.zip"}}
{{- else -}}
{{$fileName = "act-unsupported.zip"}}
{{- end -}}
{{- else -}}
{{$fileName = "act-unsupported.tar.gz"}}
{{- end -}}

https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}
`,
		},
		Tool{
			Owner:          "ko-build",
			Repo:           "ko",
			Name:           "ko",
			Description:    "Build and deploy container images using Go",
			BinaryTemplate: `{{.Name}}`,
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "darwin" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "ko_%s_Darwin_x86_64.tar.gz" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "ko_%s_Darwin_arm64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "ko-unsupported.tar.gz"}}
{{- end -}}
{{- else if eq .OS "linux" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "ko_%s_Linux_x86_64.tar.gz" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "ko_%s_Linux_arm64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "ko-unsupported.tar.gz"}}
{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "ko_%s_Windows_x86_64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "ko-unsupported.tar.gz"}}
{{- end -}}
{{- else -}}
{{$fileName = "ko-unsupported.tar.gz"}}
{{- end -}}

https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}
`,
		},
		Tool{
			Owner:          "oras-project",
			Repo:           "oras",
			Name:           "oras",
			Description:    "OCI registry operations from the command line",
			BinaryTemplate: `{{.Name}}`,
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "darwin" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "oras_%s_darwin_amd64.tar.gz" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "oras_%s_darwin_arm64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "oras-unsupported.tar.gz"}}
{{- end -}}
{{- else if eq .OS "linux" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "oras_%s_linux_amd64.tar.gz" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "oras_%s_linux_arm64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "oras-unsupported.tar.gz"}}
{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "oras_%s_windows_amd64.zip" .VersionNumber}}
{{- else -}}
{{$fileName = "oras-unsupported.zip"}}
{{- end -}}
{{- else -}}
{{$fileName = "oras-unsupported.tar.gz"}}
{{- end -}}

https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}
`,
		},
		Tool{
			Owner:          "grafana",
			Repo:           "k6",
			Name:           "k6",
			Description:    "Open-source, extensible performance testing tool",
			BinaryTemplate: `{{.Name}}`,
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "darwin" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "k6-v%s-macos-amd64.zip" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "k6-v%s-macos-arm64.zip" .VersionNumber}}
{{- else -}}
{{$fileName = "k6-unsupported.zip"}}
{{- end -}}
{{- else if eq .OS "linux" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "k6-v%s-linux-amd64.tar.gz" .VersionNumber}}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{$fileName = printf "k6-v%s-linux-arm64.tar.gz" .VersionNumber}}
{{- else -}}
{{$fileName = "k6-unsupported.tar.gz"}}
{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
{{- if eq .Arch "x86_64" -}}
{{$fileName = printf "k6-v%s-windows-amd64.zip" .VersionNumber}}
{{- else -}}
{{$fileName = "k6-unsupported.zip"}}
{{- end -}}
{{- else -}}
{{$fileName = "k6-unsupported.tar.gz"}}
{{- end -}}

https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}
`,
		})

	// Claude Code CLI
	tools = append(tools,
		Tool{
			Owner:          "anthropics",
			Repo:           "claude-code",
			Name:           "claude",
			Description:    "Claude Code.",
			VerifyStrategy: ClaudeShasumStrategy,
			VerifyTemplate: `https://storage.googleapis.com/claude-code-dist-86c565f3-f756-42ad-8dfa-d59b1c096819/claude-code-releases/{{.VersionNumber}}/manifest.json`, VersionStrategy: GitHubVersionStrategy,
			URLTemplate: `
{{$os := .OS}}
{{$arch := .Arch}}

{{ if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
{{ $arch = "x64" }}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{ $arch = "arm64" }}
{{- end}}

{{ if HasPrefix .OS "ming" -}}
{{ $os = "windows" }}
{{- else if eq .OS "darwin" -}}
{{ $os = "darwin" }}
{{- else -}}
{{ $os = "linux" }}
{{- end -}}

https://storage.googleapis.com/claude-code-dist-86c565f3-f756-42ad-8dfa-d59b1c096819/claude-code-releases/{{.VersionNumber}}/{{$os}}-{{$arch}}/claude
`})

	// Amp CLI
	tools = append(tools,
		Tool{
			Owner:           "sourcegraph",
			Repo:            "amp",
			Name:            "amp",
			Description:     "Amp - the frontier coding agent for your terminal and editor.",
			VerifyStrategy:  AmpShasumStrategy,
			VersionStrategy: AmpStrategy,
			VerifyTemplate: `{{$os := .OS}}
{{$arch := .Arch}}

{{ if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
{{ $arch = "x64" }}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{ $arch = "arm64" }}
{{- end}}

{{ if HasPrefix .OS "ming" -}}
{{ $os = "windows" }}
{{- else if eq .OS "darwin" -}}
{{ $os = "darwin" }}
{{- else -}}
{{ $os = "linux" }}
{{- end -}}

https://static.ampcode.com/cli/{{.Version}}/{{$os}}-{{$arch}}-amp.sha256`,
			URLTemplate: `
{{$os := .OS}}
{{$arch := .Arch}}
{{$ext := ""}}

{{ if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
{{ $arch = "x64" }}
{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{ $arch = "arm64" }}
{{- end}}

{{ if HasPrefix .OS "ming" -}}
{{ $os = "windows" }}
{{ $ext = ".exe" }}
{{- else if eq .OS "darwin" -}}
{{ $os = "darwin" }}
{{- else -}}
{{ $os = "linux" }}
{{- end -}}

https://static.ampcode.com/cli/{{.Version}}/amp-{{$os}}-{{$arch}}{{$ext}}
`})

	tools = append(tools,
		Tool{
			Owner:           "helm",
			Repo:            "helm",
			Name:            "helm",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "The Kubernetes Package Manager: Think of it like apt/yum/homebrew for Kubernetes.",
			URLTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := "tar.gz"}}

						{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
							{{ $arch = "amd64" }}
						{{- else if eq .Arch "armv7l" -}}
							{{ $arch = "arm" }}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = "zip"}}
						{{- end -}}

						https://get.helm.sh/helm-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "helmfile",
			Repo:        "helmfile",
			Name:        "helmfile",
			Description: "Deploy Kubernetes Helm Charts",
			BinaryTemplate: `{{$arch := ""}}
						{{- if eq .Arch "x86_64" -}}
						{{$arch = "amd64"}}
						{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
						{{$arch = "arm64"}}
						{{- end -}}

						{{$os := .OS}}
						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{- end -}}

					helmfile_{{.VersionNumber}}_{{$os}}_{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:          "micahkepe",
			Repo:           "jsongrep",
			Name:           "jg",
			Description:    "A CLI tool for filtering JSON data with a jq-like syntax.",
			BinaryTemplate: `jg`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-unknown-linux-musl"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-apple-darwin"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{$ext = "zip"}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-pc-windows-msvc"}}
	{{- end -}}
{{- end -}}
https://github.com/micahkepe/jsongrep/releases/download/{{.Version}}/jsongrep-{{.VersionNumber}}-{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "jqlang",
			Repo:        "jq",
			Name:        "jq",
			Description: "jq is a lightweight and flexible command-line JSON processor",
			BinaryTemplate: `
				{{- if or (eq .Version "jq-1.6") (eq .Version "jq-1.5") -}}
					{{$os := .OS}}
					{{$ext := ""}}
					{{- if eq .OS "darwin" -}}
						{{$os = "osx-amd"}}
					{{- else if HasPrefix .OS "ming" -}}
						{{$os = "win"}}
						{{$ext = ".exe"}}
					{{- end -}}

					{{$arch := ""}}
					{{- if or (eq .Arch "x86_64") (eq .Arch "arm64") (eq .Arch "aarch64") -}}
						{{$arch = "64"}}
					{{- else -}}
						{{$arch = "32"}}
					{{- end -}}

					{{.Version}}/jq-{{$os}}{{$arch}}{{$ext}}
				{{- else -}}

					{{$os := .OS}}
					{{$ext := ""}}
					{{- if eq .OS "darwin" -}}
						{{$os = "macos"}}
					{{- else if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = ".exe"}}
					{{- end -}}

					{{$arch := .Arch}}
					{{- if eq .Arch "x86_64" -}}
						{{$arch = "amd64"}}
					{{- else if eq .Arch "aarch64" -}}
						{{$arch = "arm64"}}
					{{- else if or (eq .Arch "armv6l") (eq .Arch "armv7l") -}}
						{{$arch = "armhf"}}
					{{- end -}}

					{{.Version}}/jq-{{$os}}-{{$arch}}{{$ext}}
				{{- end -}}`,
		})

	// https://dl.k8s.io/release/v1.22.2/bin/darwin/amd64/kubectl
	tools = append(tools,
		Tool{
			Owner:           "kubernetes",
			Repo:            "kubernetes",
			Name:            "kubectl",
			VersionStrategy: k8sVersionStrategy,
			Description:     "Run commands against Kubernetes clusters",
			URLTemplate: `{{$arch := "arm"}}

{{- if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- end -}}

{{- if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}

{{- if eq .Arch "arm64" -}}
{{$arch = "arm64"}}
{{- end -}}

{{$ext := ""}}
{{$os := .OS}}

{{ if HasPrefix .OS "ming" -}}
{{$ext = ".exe"}}
{{$os = "windows"}}
{{- end -}}

https://dl.k8s.io/release/{{.Version}}/bin/{{$os}}/{{$arch}}/kubectl{{$ext}}`})

	tools = append(tools,
		Tool{
			Owner:          "ahmetb",
			Repo:           "kubectx",
			Name:           "kubectx",
			Description:    "Faster way to switch between clusters.",
			BinaryTemplate: `kubectx`,
			NoExtension:    true,
		})

	tools = append(tools,
		Tool{
			Owner:          "ahmetb",
			Repo:           "kubectx",
			Name:           "kubens",
			Description:    "Switch between Kubernetes namespaces smoothly.",
			BinaryTemplate: `kubens`,
			NoExtension:    true,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "kind",
			Name:        "kind",
			Description: "Run local Kubernetes clusters using Docker container nodes.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}-windows-amd64
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "aarch64" -}}
	{{.Name}}-darwin-arm64
	{{- else if eq .Arch "arm64" -}}
	{{.Name}}-darwin-arm64
	{{- else -}}
	{{.Name}}-darwin-amd64
	{{- end -}}
{{- else if eq .Arch "armv6l" -}}
{{.Name}}-linux-arm
{{- else if eq .Arch "armv7l" -}}
{{.Name}}-linux-arm
{{- else if eq .Arch "aarch64" -}}
{{.Name}}-linux-arm64
{{- else -}}
{{.Name}}-linux-amd64
{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "k3s-io",
			Repo:        "k3s",
			Name:        "k3s",
			Description: "Lightweight Kubernetes",
			BinaryTemplate: `
{{- if eq .OS "darwin" -}}
{{.Name}}-darwin
{{ else if eq .Arch "aarch64" -}}
{{.Name}}-arm64
{{- else -}}
{{.Name}}
{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "etcd-io",
			Repo:        "etcd",
			Name:        "etcd",
			Description: "Distributed reliable key-value store for the most critical data of a distributed system.",
			BinaryTemplate: `
					{{$ext := "zip"}}
					{{- if eq .OS "linux" -}}
						{{$ext = "tar.gz"}}
					{{- end -}}

					{{$arch := .Arch}}
					{{ if (eq .Arch "x86_64") -}}
						{{$arch = "amd64"}}
					{{- else if eq .Arch "aarch64" -}}
						{{$arch = "arm64"}}
					{{- end -}}

					{{$osString:= .OS}}
					{{ if HasPrefix .OS "ming" -}}
						{{$osString = "windows"}}
					{{- end -}}

					{{.Name}}-{{.Version}}-{{$osString}}-{{$arch}}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cnrancher",
			Repo:        "autok3s",
			Name:        "autok3s",
			Description: "Run Rancher Lab's lightweight Kubernetes distribution k3s everywhere.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}_windows_amd64.exe
	{{- else if eq .OS "darwin" -}}
	{{.Name}}_darwin_amd64
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}_linux_arm
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}_linux_arm
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}_linux_arm64
	{{- else -}}
	{{.Name}}_linux_amd64
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "devspace-sh",
			Repo:        "devspace",
			Name:        "devspace",
			Description: "Automate your deployment workflow with DevSpace and develop software directly inside Kubernetes.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}-windows-amd64.exe
	{{- else if and (eq .OS "darwin") (eq .Arch "aarch64") -}}
	{{.Name}}-darwin-arm64
	{{- else if and (eq .OS "darwin") -}}
	{{.Name}}-darwin-amd64
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-linux-arm64
	{{- else -}}
	{{.Name}}-linux-amd64
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "loft-sh",
			Repo:        "devpod",
			Name:        "devpod",
			Description: "Codespaces but open-source, client-only and unopinionated: Works with any IDE and lets you use any cloud, kubernetes or just localhost docker.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}-windows-amd64.exe
{{- else if eq .OS "darwin" -}}
  {{- if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
{{.Name}}-darwin-arm64
  {{- else -}}
{{.Name}}-darwin-amd64
  {{- end -}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
{{.Name}}-linux-arm64
{{- else -}}
{{.Name}}-linux-amd64
{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "discord-updater",
			Name:        "discord-updater",
			Description: "Discord updater tool.",
			BinaryTemplate: `{{$binary := "discord-updater-not-available"}}
{{- if eq .OS "linux" -}}
  {{- if eq .Arch "aarch64" -}}
    {{$binary = "discord-updater-arm64"}}
  {{- else -}}
    {{$binary = "discord-updater"}}
  {{- end -}}
{{- end -}}
{{$binary}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "rhysd",
			Repo:        "actionlint",
			Name:        "actionlint",
			Description: "Static checker for GitHub Actions workflow files.",
			BinaryTemplate: `{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{$ext := "tar.gz"}}
			{{- if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- else if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{$ext = "zip"}}
			{{- end -}}

			{{$filename := ""}}
			{{- if and $osStr $arch -}}
			{{$filename = printf "actionlint_%s_%s_%s.%s" .VersionNumber $osStr $arch $ext}}
			{{- else -}}
			{{$filename = "actionlint-unsupported.tar.gz"}}
			{{- end -}}

			{{$filename}}`,
		},
		Tool{
			Owner:       "sigoden",
			Repo:        "dufs",
			Name:        "dufs",
			Description: "A file server that supports static serving, uploading",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}-{{.Version}}-{{.Arch}}-pc-windows-msvc.zip
{{- else if eq .OS "darwin" -}}
{{.Name}}-{{.Version}}-{{if eq .Arch "arm64"}}aarch64{{else}}{{.Arch}}{{end}}-apple-darwin.tar.gz
{{- else if eq .OS "linux" -}}
{{.Name}}-{{.Version}}-{{if eq .Arch "arm64"}}aarch64{{else}}{{.Arch}}{{end}}-unknown-linux-musl.tar.gz
{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "tilt-dev",
			Repo:        "tilt",
			Name:        "tilt",
			Description: "A multi-service dev environment for teams on Kubernetes.",
			BinaryTemplate: `{{$version:=slice .Version 1}}
	{{ if HasPrefix .OS "ming" -}}
	{{.Name}}.{{$version}}.windows.x86_64.zip
	{{- else if and (eq .OS "darwin") (eq .Arch "aarch64") -}}
	{{.Name}}.{{$version}}.mac.arm64.tar.gz
	{{- else if eq .OS "darwin" -}}
	{{.Name}}.{{$version}}.mac.x86_64.tar.gz
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}.{{$version}}.linux.arm.tar.gz
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}.{{$version}}.linux.arm.tar.gz
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}.{{$version}}.linux.arm64.tar.gz
	{{- else -}}
	{{.Name}}.{{$version}}.linux.x86_64.tar.gz
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "k3d-io",
			Repo:        "k3d",
			Name:        "k3d",
			Description: "Helper to run Rancher Lab's k3s in Docker.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}-windows-amd64.exe
	{{- else if eq .OS "darwin" -}}
	{{.Name}}-darwin-amd64
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}-linux-arm
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}-linux-arm
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-linux-arm64
	{{- else -}}
	{{.Name}}-linux-amd64
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "k8sgpt-ai",
			Repo:        "k8sgpt",
			Name:        "k8sgpt",
			Description: "Kubernetes AI diagnostic tool and companion for cluster operators.",
			// Pinned to v0.4.36, transient: v0.4.38 (latest) shipped no binaries,
			// only an SBOM. Upstream issue k8sgpt-ai/k8sgpt#1775
			// https://github.com/k8sgpt-ai/k8sgpt/issues/1775
			// Unpin once binaries are restored.
			Version:        "v0.4.36",
			BinaryTemplate: `k8sgpt`,
			URLTemplate: `
{{$os := ""}}
{{$arch := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{$os = "Linux"}}
	{{- if eq .Arch "x86_64" -}}{{$arch = "x86_64"}}{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}{{$arch = "arm64"}}{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{$os = "Darwin"}}
	{{- if eq .Arch "x86_64" -}}{{$arch = "x86_64"}}{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}{{$arch = "arm64"}}{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{$os = "Windows"}}
	{{$ext = "zip"}}
	{{- if eq .Arch "x86_64" -}}{{$arch = "x86_64"}}{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}{{$arch = "arm64"}}{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/k8sgpt_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "k3sup",
			Name:        "k3sup",
			Description: "Bootstrap Kubernetes with k3s over SSH < 1 min.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}.exe
	{{- else if eq .OS "darwin" -}}
	{{.Name}}-darwin
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-arm64
	{{- else -}}
	{{.Name}}
	{{- end -}}`,
		})
	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "arkade",
			Name:        "arkade",
			Description: "Portable marketplace for downloading your favourite DevOps CLIs and installing helm charts, with a single command.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
			{{.Name}}.exe
			{{- else if eq .OS "darwin" -}}
				{{ if eq .Arch "arm64" -}}
				{{.Name}}-darwin-arm64
				{{- else -}}
				{{.Name}}-darwin
				{{- end -}}
			{{- else if eq .Arch "armv6l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "armv7l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "aarch64" -}}
			{{.Name}}-arm64
			{{- else -}}
			{{.Name}}
			{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "gha-bump",
			Name:        "gha-bump",
			Description: "GitHub Actions dependency bump tool.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}.exe
	{{- else if eq .OS "darwin" -}}
	{{.Name}}-darwin
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-arm64
	{{- else -}}
	{{.Name}}
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "kubetrim",
			Name:        "kubetrim",
			Description: "Tidy up old Kubernetes clusters from kubeconfig.",
			URLTemplate: `{{$fileName := ""}}
{{- if HasPrefix .OS "ming" -}}
{{$fileName = "kubetrim.exe.tgz"}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "arm64" -}}
	{{$fileName = "kubetrim-darwin-arm64.tgz"}}
	{{- else -}}
	{{$fileName = "kubetrim-darwin.tgz"}}
	{{- end -}}
{{- else if eq .Arch "armv7l" -}}
{{$fileName = "kubetrim-armhf.tgz"}}
{{- else if eq .Arch "aarch64" -}}
{{$fileName = "kubetrim-arm64.tgz"}}
{{- else -}}
{{$fileName = "kubetrim.tgz"}}
{{- end -}}
https://github.com/alexellis/kubetrim/releases/download/{{.Version}}/{{$fileName}}`,
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}.exe
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "arm64" -}}
	{{.Name}}-darwin-arm64
	{{- else -}}
	{{.Name}}-darwin
	{{- end -}}
{{- else if eq .Arch "armv6l" -}}
{{.Name}}-armhf
{{- else if eq .Arch "armv7l" -}}
{{.Name}}-armhf
{{- else if eq .Arch "aarch64" -}}
{{.Name}}-arm64
{{- else -}}
{{.Name}}
{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "run-job",
			Name:        "run-job",
			Description: "Run a Kubernetes Job and get the logs when it's done.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
			{{.Name}}.exe
			{{- else if eq .OS "darwin" -}}
				{{ if eq .Arch "arm64" -}}
				{{.Name}}-darwin-arm64
				{{- else -}}
				{{.Name}}-darwin
				{{- end -}}
			{{- else if eq .Arch "armv6l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "armv7l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "aarch64" -}}
			{{.Name}}-arm64
			{{- else -}}
			{{.Name}}
			{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "inlets",
			Repo:        "mixctl",
			Name:        "mixctl",
			Description: "A tiny TCP load-balancer.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
			{{.Name}}.exe
			{{- else if eq .OS "darwin" -}}
				{{ if eq .Arch "arm64" -}}
				{{.Name}}-darwin-arm64
				{{- else -}}
				{{.Name}}-darwin
				{{- end -}}
			{{- else if eq .Arch "armv6l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "armv7l" -}}
			{{.Name}}-armhf
			{{- else if eq .Arch "aarch64" -}}
			{{.Name}}-arm64
			{{- else -}}
			{{.Name}}
			{{- end -}}`,
		})

	// The kubeseal repo has releases for both the Helm chart and the CLI
	// tool, and there's no way to filter, so the version has to be hard-coded.
	tools = append(tools,
		Tool{
			Owner:       "bitnami",
			Repo:        "sealed-secrets",
			Name:        "kubeseal",
			Version:     "v0.38.4",
			Description: "A Kubernetes controller and tool for one-way encrypted Secrets",
			BinaryTemplate: `{{$arch := ""}}
		{{- if eq .Arch "aarch64" -}}
		{{$arch = "arm64"}}
                {{- else if eq .Arch "arm64" -}}
                {{$arch = "arm64"}}
		{{- else if eq .Arch "x86_64" -}}
		{{$arch = "amd64"}}
		{{- else if eq .Arch "armv7l" -}}
		{{$arch = "arm"}}
		{{- end -}}

		{{$osStr := ""}}
		{{ if HasPrefix .OS "ming" -}}
		{{$osStr = "windows"}}
		{{- else if eq .OS "linux" -}}
		{{$osStr = "linux"}}
		{{- else if eq .OS "darwin" -}}
		{{$osStr = "darwin"}}
		{{- end -}}

		{{.Version}}/{{.Name}}-{{.VersionNumber}}-{{$osStr}}-{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "inlets",
			Repo:        "inletsctl",
			Name:        "inletsctl",
			Description: "Automates the task of creating an exit-server (tunnel server) on public cloud infrastructure.",
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .Arch "armv6l" -}}
{{$fileName = "inletsctl-armhf.tgz"}}
{{- else if eq .Arch "armv7l" }}
{{$fileName = "inletsctl-armhf.tgz"}}
{{- else if eq .Arch "aarch64" -}}
{{$fileName = "inletsctl-arm64.tgz"}}
{{ else if HasPrefix .OS "ming" -}}
{{$fileName = "inletsctl.exe.tgz"}}
{{- else if eq .OS "linux" -}}
{{$fileName = "inletsctl.tgz"}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "arm64" -}}
	{{$fileName = "inletsctl-darwin-arm64.tgz"}}
	{{- else }}
	{{$fileName = "inletsctl-darwin.tgz"}}
	{{- end -}}
{{- end -}}
https://github.com/inlets/inletsctl/releases/download/{{.Version}}/{{$fileName}}`,
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "arm64" -}}
	{{.Name}}-darwin-arm64
	{{- else if eq .Arch "x86_64" -}}
	{{.Name}}-darwin
	{{- end -}}
{{- else if eq .OS "linux" -}}
	{{- if eq .Arch "armv6l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-arm64
	{{- else -}}
	{{.Name}}
	{{- end -}}
{{- end -}}`,
		},
		Tool{
			Name:        "osm",
			Repo:        "osm",
			Owner:       "openservicemesh",
			Description: "Open Service Mesh uniformly manages, secures, and gets out-of-the-box observability features.",
			BinaryTemplate: `
	{{$osStr := ""}}
	{{ if HasPrefix .OS "ming" -}}
	{{$osStr = "windows"}}
	{{- else if eq .OS "linux" -}}
	{{$osStr = "linux"}}
	{{- else if eq .OS "darwin" -}}
	{{$osStr = "darwin"}}
	{{- end -}}
	{{.Version}}/osm-{{.Version}}-{{$osStr}}-amd64.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:           "linkerd",
			Repo:            "linkerd2",
			Name:            "linkerd2",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Ultralight, security-first service mesh for Kubernetes.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
{{.Name}}-cli-{{.Version}}-windows.exe
{{- else if eq .OS "darwin" -}}
{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
{{.Name}}-cli-{{.Version}}-darwin-arm64
{{- else -}}
{{.Name}}-cli-{{.Version}}-darwin
{{- end -}}
{{- else if eq .Arch "x86_64" -}}
{{.Name}}-cli-{{.Version}}-linux-amd64
{{- else if eq .Arch "aarch64" -}}
{{.Name}}-cli-{{.Version}}-linux-arm64
{{- end -}}
`,
		})

	tools = append(tools,
		Tool{
			Owner:           "kubernetes-sigs",
			Repo:            "kubebuilder",
			Name:            "kubebuilder",
			NoExtension:     true,
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Framework for building Kubernetes APIs using custom resource definitions (CRDs).",
			URLTemplate: `{{$arch := "arm64"}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{- if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}
			https://github.com/kubernetes-sigs/kubebuilder/releases/download/v{{.VersionNumber}}/kubebuilder_{{$osStr}}_{{$arch}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "kustomize",
			Name:        "kustomize",
			Description: "Customization of kubernetes YAML configurations",
			BinaryTemplate: `
	{{$osStr := ""}}
	{{$ext := "tar.gz"}}
	{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
	{{$osStr = "linux_amd64"}}
	{{- else if eq .Arch "aarch64" -}}
  {{$osStr = "linux_arm64"}}
	{{- end -}}
	{{- else if eq .OS "darwin" -}}
	{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
	{{$osStr = "darwin_arm64"}}
	{{- else -}}
	{{$osStr = "darwin_amd64"}}
	{{- end -}}
	{{- end -}}
	{{ if HasPrefix .OS "ming" -}}
	{{$osStr = "windows_amd64"}}
	{{- end -}}
	kustomize%2F{{.Version}}/{{.Name}}_{{.Version}}_{{$osStr}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "google",
			Repo:        "go-containerregistry",
			Name:        "crane",
			Description: "crane is a tool for interacting with remote images and registries",
			BinaryTemplate: `{{$arch := ""}}
			{{- if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
				{{$arch = "arm64"}}
			{{- else if eq .Arch "x86_64" -}}
				{{$arch = "x86_64"}}
			{{- else if eq .Arch "armv7l" -}}
				{{$arch = "armv6"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
				{{$osStr = "Windows"}}
			{{- else if eq .OS "linux" -}}
				{{$osStr = "Linux"}}
			{{- else if eq .OS "darwin" -}}
				{{$osStr = "Darwin"}}
			{{- end -}}

			{{.Version}}/go-containerregistry_{{$osStr}}_{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:           "digitalocean",
			Repo:            "doctl",
			Name:            "doctl",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Official command line interface for the DigitalOcean API.",
			BinaryTemplate: `
		{{$osStr := .OS}}
		{{ if HasPrefix .OS "ming" -}}
		{{$osStr = "windows"}}
		{{- end -}}

		{{$archStr := .Arch}}
		{{- if eq .Arch "x86_64" -}}
		{{$archStr = "amd64"}}
		{{- else if eq .Arch "armv7l" }}
		{{$archStr = ""}}
		{{- else if eq .Arch "aarch64" }}
		{{$archStr = "arm64"}}
		{{- end -}}

		{{$archiveStr := "tar.gz"}}
		{{ if eq $osStr "windows" -}}
		{{$archiveStr = "zip"}}
		{{- end -}}

		doctl-{{.VersionNumber}}-{{$osStr}}-{{$archStr}}.{{$archiveStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "eksctl-io",
			Repo:        "eksctl",
			Name:        "eksctl",
			Description: "Amazon EKS Kubernetes cluster management",
			BinaryTemplate: `
			{{$arch := ""}}
			{{$extStr := "tar.gz"}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "armv7"}}
			{{- else if eq .Arch "armv6l" -}}
			{{$arch = "armv6"}}
			{{- end -}}

			{{$os := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "Windows"}}
			{{$extStr = "zip"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "Linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "Darwin"}}
			{{- end -}}
			{{.Name}}_{{$os}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "aws",
			Repo:        "eks-anywhere",
			Name:        "eksctl-anywhere",
			Description: "Run Amazon EKS on your own infrastructure",
			BinaryTemplate: `
			{{$os := .OS}}
			{{$ext := "tar.gz"}}
			{{$arch := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- end -}}

			{{.Name}}-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "derailed",
			Repo:        "k9s",
			Name:        "k9s",
			Description: "Provides a terminal UI to interact with your Kubernetes clusters.",
			BinaryTemplate: `

		{{$extStr := "tar.gz"}}
		{{ if HasPrefix .OS "ming" -}}
		{{$extStr = "zip"}}
		{{- end -}}

		{{$os := "" }}
		{{ if HasPrefix .OS "ming" -}}
		{{$os = "Windows"}}
		{{- else if eq .OS "linux" -}}
		{{$os = "Linux"}}
		{{- else if eq .OS "darwin" -}}
		{{$os = "Darwin"}}
		{{- end -}}

		{{$arch := .Arch}}
		{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
		{{$arch = "arm64"}}
		{{- else if eq .Arch "x86_64" -}}
		{{ $arch = "amd64" }}
		{{- else if eq .Arch "armv7l" -}}
		{{$arch = "arm"}}
		{{- end -}}

		{{.Name}}_{{$os}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kluctl",
			Repo:        "kluctl",
			Name:        "kluctl",
			Description: "Kluctl is a tool to deploy applications declaratively to Kubernetes via a gitops approach.",
			BinaryTemplate: `{{$os := .OS}}
{{ if HasPrefix .OS "ming" -}}
{{$os = "windows"}}
{{- end -}}
{{$arch := .Arch}}
{{- if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- else if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}
kluctl_{{.Version}}_{{$os}}_{{$arch}}.{{if HasPrefix .OS "ming"}}zip{{else}}tar.gz{{end}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "derailed",
			Repo:        "popeye",
			Name:        "popeye",
			Description: "Scans live Kubernetes cluster and reports potential issues with deployed resources and configurations.",
			BinaryTemplate: `
			{{ $os := .OS }}
			{{ $arch := .Arch }}

			{{ if HasPrefix .OS "ming" -}}
			{{$os = "Windows"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "Linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "Darwin"}}
			{{- end -}}

			{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
				{{ $arch = "arm64" }}
			{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
			{{- else if eq .Arch "armv7l" -}}
				{{ $arch = "armv7" }}
			{{- end -}}

			{{.Version}}/{{.Name}}_{{ $os }}_{{ $arch }}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "civo",
			Repo:        "cli",
			Name:        "civo",
			Description: "CLI for interacting with your Civo resources.",
			// Pinned to v1.6.0, transient: v1.6.1 ships no binaries.
			// Unpin once release binaries are restored.
			// Previous occurrence: civo/cli#570 (v1.4.5).
			// https://github.com/civo/cli/issues/570
			Version: "v1.6.0",
			// BinaryTemplate: `civo`,
			BinaryTemplate: `

		{{$extStr := "tar.gz"}}
		{{ if HasPrefix .OS "ming" -}}
		{{$extStr = "zip"}}
		{{- end -}}

		{{$osStr := ""}}
		{{ if HasPrefix .OS "ming" -}}
		{{$osStr = "windows"}}
		{{- else if eq .OS "linux" -}}
		{{$osStr = "linux"}}
		{{- else if eq .OS "darwin" -}}
		{{$osStr = "darwin"}}
		{{- end -}}

		{{$archStr := .Arch}}
		{{- if eq .Arch "armv7l" -}}
		{{$archStr = "arm"}}
		{{- else if eq .Arch "aarch64" -}}
		{{$archStr = "arm64"}}
		{{- else if eq .Arch "x86_64" -}}
		{{$archStr = "amd64"}}
		{{- end -}}

		{{.Version}}/{{.Name}}-{{.VersionNumber}}-{{$osStr}}-{{$archStr}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "consul",
			Name:            "consul",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "A solution to connect and configure applications across dynamic, distributed infrastructure",
			URLTemplate: `
				{{$arch := ""}}
				{{- if eq .Arch "x86_64" -}}
				{{$arch = "amd64"}}
				{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "armv7l" -}}
				{{$arch = "arm"}}
				{{- end -}}

				{{$os := .OS}}
				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{- end -}}

				https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "terraform",
			Name:            "terraform",
			VersionStrategy: GitHubVersionStrategy,
			VerifyStrategy:  HashicorpShasumStrategy,
			VerifyTemplate: `
https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_SHA256SUMS
`,
			Description: "Infrastructure as Code for major cloud providers.",
			URLTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- end -}}

			{{$os := .OS}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- end -}}

			https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:       "terraform-docs",
			Repo:        "terraform-docs",
			Name:        "terraform-docs",
			Description: "Generate documentation from Terraform modules in various output formats.",
			BinaryTemplate: `
			{{$extStr := ".tar.gz"}}
			{{ if HasPrefix .OS "ming" -}}
			{{$extStr = ".zip"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$archStr := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$archStr = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$archStr = "arm64"}}
			{{- end -}}

			{{.Version}}/{{.Name}}-{{.Version}}-{{$osStr}}-{{$archStr}}{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "gruntwork-io",
			Repo:        "terragrunt",
			Name:        "terragrunt",
			Description: "Terragrunt is a thin wrapper for Terraform that provides extra tools for working with multiple Terraform modules",
			BinaryTemplate: `
			{{$extStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$extStr = ".exe"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$archStr := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$archStr = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$archStr = "arm64"}}
			{{- end -}}

			{{.Version}}/{{.Name}}_{{$osStr}}_{{$archStr}}{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "opentofu",
			Repo:            "opentofu",
			Name:            "tofu",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "OpenTofu lets you declaratively manage your cloud infrastructure",
			BinaryTemplate: `
			{{$extStr := ".zip"}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$archStr := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$archStr = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$archStr = "arm64"}}
			{{- end -}}

			{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$archStr}}{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "vagrant",
			Name:            "vagrant",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Tool for building and distributing development environments.",
			URLTemplate: `{{$arch := .Arch}}

	{{- if eq .Arch "x86_64" -}}
	{{$arch = "amd64"}}
	{{- else if eq .Arch "armv7l" -}}
	{{$arch = "arm"}}
	{{- end -}}

	{{$os := .OS}}
	{{ if HasPrefix .OS "ming" -}}
	{{$os = "windows"}}
	{{- end -}}

	https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "packer",
			Name:            "packer",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Build identical machine images for multiple platforms from a single source configuration.",
			URLTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
            {{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- end -}}

			{{$os := .OS}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- end -}}

			https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "waypoint",
			Name:            "waypoint",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Easy application deployment for Kubernetes and Amazon ECS",
			URLTemplate: `
			{{$arch := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
            {{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- end -}}

			{{$os := .OS}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- end -}}

			https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`})

	tools = append(tools,
		Tool{
			Owner:       "cli",
			Repo:        "cli",
			Name:        "gh",
			Description: "GitHub's official command line tool.",
			BinaryTemplate: `

	{{$extStr := "tar.gz"}}
	{{ if HasPrefix .OS "ming" -}}
	{{$extStr = "zip"}}
	{{- else if eq .OS "darwin" -}}
	{{$extStr = "zip"}}
	{{- end -}}

	{{$osStr := ""}}
	{{ if HasPrefix .OS "ming" -}}
	{{$osStr = "windows"}}
	{{- else if eq .OS "linux" -}}
	{{$osStr = "linux"}}
	{{- else if eq .OS "darwin" -}}
	{{$osStr = "macOS"}}
	{{- end -}}

	{{$archStr := .Arch}}
	{{- if eq .Arch "aarch64" -}}
	{{$archStr = "arm64"}}
	{{- else if eq .Arch "x86_64" -}}
	{{$archStr = "amd64"}}
	{{- end -}}

	{{.Version}}/gh_{{.VersionNumber}}_{{$osStr}}_{{$archStr}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "charmbracelet",
			Repo:        "glow",
			Name:        "glow",
			Description: "Render markdown on the CLI, with pizzazz! 💅🏻",
			BinaryTemplate: `{{$extStr := "tar.gz"}}
{{ if HasPrefix .OS "ming" -}}
{{$extStr = "zip"}}
{{- end -}}

{{$osStr := ""}}
{{ if HasPrefix .OS "ming" -}}
{{$osStr = "Windows"}}
{{- else if eq .OS "linux" -}}
{{$osStr = "Linux"}}
{{- else if eq .OS "darwin" -}}
{{$osStr = "Darwin"}}
{{- end -}}

{{$archStr := .Arch}}
{{- if eq .Arch "aarch64" -}}
{{$archStr = "arm64"}}
{{- else if eq .Arch "x86_64" -}}
{{$archStr = "x86_64"}}
{{- end -}}

{{.Version}}/glow_{{.VersionNumber}}_{{$osStr}}_{{$archStr}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "buildpacks",
			Repo:        "pack",
			Name:        "pack",
			Description: "Build apps using Cloud Native Buildpacks.",
			BinaryTemplate: `

	{{$osStr := ""}}
	{{ if HasPrefix .OS "ming" -}}
	{{$osStr = "windows"}}
	{{- else if eq .OS "linux" -}}
	{{$osStr = "linux"}}
	{{- else if eq .OS "darwin" -}}
	{{$osStr = "macos"}}
	{{- end -}}

	{{$extStr := "tgz"}}
	{{ if HasPrefix .OS "ming" -}}
	{{$extStr = "zip"}}
	{{- end -}}

	{{.Version}}/pack-{{.Version}}-{{$osStr}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "docker",
			Repo:        "buildx",
			Name:        "buildx",
			Description: "Docker CLI plugin for extended build capabilities with BuildKit.",
			BinaryTemplate: `
				{{$extStr := ""}}
				{{ if HasPrefix .OS "ming" -}}
				{{$extStr = ".exe"}}
				{{- end -}}

				{{$osStr := ""}}
				{{ if HasPrefix .OS "ming" -}}
				{{$osStr = "windows"}}
				{{- else if eq .OS "linux" -}}
				{{$osStr = "linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$osStr = "darwin"}}
				{{- end -}}

				{{$archStr := .Arch}}
				{{- if eq .Arch "armv6l" -}}
				{{$archStr = "arm-v6"}}
				{{- else if eq .Arch "armv7l" -}}
				{{$archStr = "arm-v7"}}
			    {{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$archStr = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
				{{$archStr = "amd64"}}
				{{- end -}}

				{{.Version}}/{{.Name}}-{{.Version}}.{{$osStr}}-{{$archStr}}{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "hey",
			Name:        "hey",
			Description: "Load testing tool",
			BinaryTemplate: `
			{{$osStr := ""}}
			{{- if eq .OS "linux" -}}
				{{- if eq .Arch "x86_64" -}}
					{{$osStr = ""}}
				{{- else if eq .Arch "aarch64" -}}
					{{$osStr = "-linux-arm64"}}
				{{- else if eq .Arch "armv7l" -}}
					{{$osStr = "-linux-armv7"}}
				{{- end -}}
			{{- else if eq .OS "darwin" -}}
				{{- if eq .Arch "x86_64" -}}
					{{$osStr = "-darwin-amd64"}}
				{{- else if eq .Arch "arm64" -}}
					{{$osStr = "-darwin-arm64"}}
				{{- end -}}
			{{ else if HasPrefix .OS "ming" -}}
				{{$osStr =".exe"}}
			{{- end -}}

			{{.Name}}{{$osStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes",
			Repo:        "kops",
			Name:        "kops",
			Description: "Production Grade K8s Installation, Upgrades, and Management.",
			BinaryTemplate: `
	{{$osStr := ""}}
	{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
	{{$osStr = "linux-amd64"}}
	{{- else if eq .Arch "aarch64" -}}
	{{$osStr = "linux-arm64"}}
	{{- end -}}
	{{- else if eq .OS "darwin" -}}
	{{$osStr = "darwin-amd64"}}
	{{ else if HasPrefix .OS "ming" -}}
	{{$osStr ="windows-amd64"}}
	{{- end -}}

	{{.Version}}/{{.Name}}-{{$osStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "krew",
			Name:        "krew",
			Description: "Package manager for kubectl plugins.",
			URLTemplate: `
			{{$osStr := ""}}
			{{- if eq .OS "linux" -}}
			{{- if eq .Arch "x86_64" -}}
			{{$osStr = "linux_amd64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$osStr = "linux_arm"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$osStr = "linux_arm64"}}
			{{- end -}}
			{{- else if eq .OS "darwin" -}}
			{{-  if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$osStr = "darwin_arm64"}}
			{{- else if eq .Arch "x86_64" -}}
			{{$osStr = "darwin_amd64"}}
			{{- end -}}
			{{ else if HasPrefix .OS "ming" -}}
			{{- if eq .Arch "x86_64" -}}
			{{$osStr ="windows_amd64"}}
			{{- end -}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-{{$osStr}}.tar.gz`,
			BinaryTemplate: `
			{{$osStr := ""}}
			{{- if eq .OS "linux" -}}
			{{- if eq .Arch "x86_64" -}}
			{{$osStr = "linux_amd64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$osStr = "linux_arm"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$osStr = "linux_arm64"}}
			{{- end -}}
			{{- else if eq .OS "darwin" -}}
			{{-  if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$osStr = "darwin_arm64"}}
			{{- else if eq .Arch "x86_64" -}}
			{{$osStr = "darwin_amd64"}}
			{{- end -}}
			{{ else if HasPrefix .OS "ming" -}}
			{{-  if eq .Arch "x86_64" -}}
			{{$osStr ="windows_amd64"}}
			{{- end -}}
			{{- end -}}
			{{.Name}}-{{$osStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes",
			Repo:        "minikube",
			Name:        "minikube",
			Description: "Runs the latest stable release of Kubernetes, with support for standard Kubernetes features.",
			BinaryTemplate: `{{$arch := .Arch}}
			{{ if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "armv6l" -}}
			{{$arch = "armv6"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$ext := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$ext = ".exe"}}
			{{- end -}}

			{{.Version}}/{{.Name}}-{{$osStr}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "stern",
			Repo:        "stern",
			Name:        "stern",
			Description: "Multi pod and container log tailing for Kubernetes.",
			BinaryTemplate: `{{$arch := .Arch}}

{{- if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- else if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- else if eq .Arch "armv7l" -}}
{{$arch = "arm"}}
{{- end -}}

{{$os := .OS}}
{{$ext := "tar.gz"}}

{{ if HasPrefix .OS "ming" -}}
{{$os = "windows"}}
{{- end -}}

{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "boz",
			Repo:        "kail",
			Name:        "kail",
			Description: "Kubernetes log viewer.",
			BinaryTemplate: `
			{{ $os := .OS }}
			{{ $arch := .Arch }}

			{{- if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- end -}}

			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- end -}}

			{{.Version}}/{{.Name}}_v{{.VersionNumber}}_{{$os}}_{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "mikefarah",
			Repo:        "yq",
			Name:        "yq",
			Description: "Portable command-line YAML processor.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}_windows_amd64.exe
	{{- else if eq .OS "darwin" -}}
	{{.Name}}_darwin_amd64
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}_linux_arm
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}_linux_arm
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}_linux_arm64
	{{- else -}}
	{{.Name}}_linux_amd64
	{{- end -}}`,
		})
	tools = append(tools,
		Tool{
			Owner:       "aquasecurity",
			Repo:        "kube-bench",
			Name:        "kube-bench",
			Description: "Checks whether Kubernetes is deployed securely by running the checks documented in the CIS Kubernetes Benchmark.",
			BinaryTemplate: `
{{$arch := "arm"}}
{{$os := .OS}}

{{- if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- else if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- else if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}

{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "gohugoio",
			Repo:        "hugo",
			Name:        "hugo",
			Description: "Static HTML and CSS website generator.",
			BinaryTemplate: `
			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "Windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "Linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "macOS"}}
			{{- end -}}

			{{$archStr := "64bit"}}
			{{- if eq .Arch "armv7l" -}}
			{{$archStr = "ARM"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$archStr = "ARM64"}}
			{{- end -}}

			{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}-{{$archStr}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "docker",
			Repo:        "compose",
			Name:        "docker-compose",
			Description: "Define and run multi-container applications with Docker.",
			BinaryTemplate: `
{{$arch := .Arch}}

{{$osStr := ""}}
{{ if HasPrefix .OS "ming" -}}
{{$osStr = "windows"}}
{{- else if eq .OS "linux" -}}
{{$osStr = "linux"}}
  {{- if eq .Arch "armv7l" -}}
  {{ $arch = "armv7"}}
  {{- end }}
{{- else if eq .OS "darwin" -}}
{{$osStr = "darwin"}}
{{- if eq .Arch "arm64" -}}
{{ $arch = "aarch64"}}
{{- end -}}
{{- end -}}
{{$ext := ""}}
{{ if HasPrefix .OS "ming" -}}
{{$ext = ".exe"}}
{{- end -}}

{{.Version}}/{{.Name}}-{{$osStr}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "open-policy-agent",
			Repo:        "opa",
			Name:        "opa",
			Description: "General-purpose policy engine that enables unified, context-aware policy enforcement across the entire stack.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
			{{.Name}}_windows_amd64.exe
			{{- else if eq .OS "darwin" -}}
			{{.Name}}_darwin_amd64
			{{- else -}}
			{{.Name}}_linux_amd64
			{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "minio",
			Repo:        "mc",
			Name:        "mc",
			Description: "MinIO Client is a replacement for ls, cp, mkdir, diff and rsync commands for filesystems and object storage.",
			// MinIO retired the dl.min.io/client/mc/release/ URLs (now 410
			// Gone) and moved distribution to GitHub releases, with assets
			// named mc.{os}-{arch}.{RELEASE_TAG}. Permanent: use
			// BinaryTemplate against the GitHub release, not a URLTemplate.
			// 32-bit arm (armv6l/armv7l) is no longer built upstream, so it
			// is intentionally absent and must 404 rather than fall back.
			BinaryTemplate: `{{$arch := .Arch}}
			{{ if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv6l" -}}
			{{$arch = "arm"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- end -}}
			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}
			{{$ext := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$ext = ".exe"}}
			{{- end -}}
			{{.Name}}.{{$osStr}}-{{$arch}}.{{.VersionNumber}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "nats-io",
			Repo:        "natscli",
			Name:        "nats",
			Description: "Utility to interact with and manage NATS.",
			BinaryTemplate: `{{$arch := .Arch}}
			{{ if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "armv6l" -}}
			{{$arch = "arm6"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm7"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{.Version}}/{{.Name}}-{{.VersionNumber}}-{{$osStr}}-{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:       "argoproj",
			Repo:        "argo-cd",
			Name:        "argocd",
			Description: "Declarative, GitOps continuous delivery tool for Kubernetes.",
			BinaryTemplate: `
			{{$arch := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$ext := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$ext = ".exe"}}
			{{- end -}}

			{{.Version}}/argocd-{{$osStr}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "argoproj",
			Repo:           "argo-workflows",
			Name:           "argo",
			Description:    "Workflow Engine for Kubernetes.",
			BinaryTemplate: `argo`,
			URLTemplate: `
			{{$arch := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/argo-{{$osStr}}-{{$arch}}{{if HasPrefix .OS "ming"}}.exe{{end}}.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "containerd",
			Repo:        "nerdctl",
			Name:        "nerdctl",
			Description: "Docker-compatible CLI for containerd, with support for Compose",
			BinaryTemplate: `
{{ $file := "" }}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "armv6l" -}}
		{{ $file = "arm-v7.tar.gz" }}
	{{- else if eq .Arch "armv7l" -}}
		{{ $file = "arm-v7.tar.gz" }}
	{{- else if eq .Arch "aarch64" -}}
		{{ $file = "arm64.tar.gz" }}
	{{- else -}}
		{{ $file = "amd64.tar.gz" }}
	{{- end -}}
{{- end -}}

{{.Version}}/{{.Name}}-{{.VersionNumber}}-{{.OS}}-{{$file}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "istio",
			Repo:        "istio",
			Name:        "istioctl",
			Description: "Service Mesh to establish a programmable, application-aware network using the Envoy service proxy.",
			BinaryTemplate: `
				{{$arch := .Arch}}
				{{ if eq .Arch "x86_64" -}}
				{{$arch = "amd64"}}
				{{- else if eq .Arch "arm" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "armv6l" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "armv7l" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$versionString:=(printf "%s-%s" .OS $arch)}}
				{{ if HasPrefix .OS "ming" -}}
				{{$versionString = "win"}}
				{{- else if eq .OS "darwin" -}}
				{{$versionString = "osx"}}
					{{ if eq .Arch "arm64" -}}
					{{$versionString = "osx-arm64"}}
					{{- end -}}
				{{- end -}}

				{{$ext := ".tar.gz"}}
				{{ if HasPrefix .OS "ming" -}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{.Version}}/{{.Name}}-{{.VersionNumber}}-{{$versionString}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "tektoncd",
			Repo:        "cli",
			Name:        "tkn",
			Description: "A CLI for interacting with Tekton.",
			BinaryTemplate: `
				{{$arch := .Arch}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "x86_64"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString:= .OS}}
				{{ if HasPrefix .OS "ming" -}}
				{{$osString = "Windows"}}
				{{- else if eq .OS "darwin" -}}
				{{$osString = "Darwin"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "Linux"}}
				{{- end -}}

				{{$ext := ".tar.gz"}}
				{{ if HasPrefix .OS "ming" -}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{.Version}}/tkn_{{.VersionNumber}}_{{$osString}}_{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "inlets",
			Repo:        "inlets-pro",
			Name:        "inlets-pro",
			Description: "Cloud Native Tunnel for HTTP and TCP traffic.",
			BinaryTemplate: `
			{{$arch := ""}}
			{{$os := ""}}
			{{$ext := ""}}

			{{- if eq .Arch "aarch64" -}}
            {{$arch = "-arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "-arm64"}}
			{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
			{{$arch = "-armhf"}}
			{{- end -}}

			{{ if eq .OS "darwin" -}}
			{{$os = "-darwin"}}
			{{ else if HasPrefix .OS "ming" -}}
			{{$ext = ".exe"}}
			{{- end -}}
			{{.Name}}{{$os}}{{$arch}}{{$ext}}`,
		})

	// kim is no longer maintained (last release Oct 2021), removed from arkade.

	tools = append(tools,
		Tool{
			Owner:       "MoonshotAI",
			Repo:        "kimi-cli",
			Name:        "kimi",
			Description: "CLI for the Kimi AI assistant.",
			URLTemplate: `
{{$arch := .Arch}}
{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
{{$arch = "x86_64"}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
{{$arch = "aarch64"}}
{{- end -}}
{{$os := .OS}}
{{$ext := "tar.gz"}}
{{- if or (HasPrefix .OS "ming") (eq .OS "windows") -}}
{{$os = "pc-windows-msvc"}}
{{$ext = "zip"}}
{{- else if eq .OS "darwin" -}}
{{$os = "apple-darwin"}}
{{- else if eq .OS "linux" -}}
{{$os = "unknown-linux-gnu"}}
{{- end -}}
https://github.com/MoonshotAI/kimi-cli/releases/download/{{.Version}}/kimi-{{.Version}}-{{$arch}}-{{$os}}.{{$ext}}`,
			BinaryTemplate: `kimi`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "aquasecurity",
			Repo:        "trivy",
			Name:        "trivy",
			Description: "Vulnerability Scanner for Containers and other Artifacts, Suitable for CI.",
			BinaryTemplate: `
				{{$arch := .Arch}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "64bit"}}
				{{- else if eq .Arch "armv7l" -}}
				{{$arch = "ARM"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "ARM64"}}
				{{- end -}}

				{{$osString:= .OS}}
				{{ if HasPrefix .OS "darwin" -}}
				{{$osString = "macOS"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "Linux"}}
				{{- end -}}

				{{$ext := ".tar.gz"}}

				{{.Version}}/trivy_{{.VersionNumber}}_{{$osString}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "fluxcd",
			Repo:        "flux2",
			Name:        "flux",
			Description: "Continuous Delivery solution for Kubernetes powered by GitOps Toolkit.",
			BinaryTemplate: `
				{{$arch := .Arch}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "amd64"}}
				{{- else if eq .Arch "armv7l" -}}
				{{$arch = "arm"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString := ""}}
				{{ if HasPrefix .OS "ming" -}}
				{{$osString = "windows"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$osString = "darwin"}}
				{{- end -}}

				{{$ext := ".tar.gz"}}
				{{ if HasPrefix .OS "ming" -}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osString}}_{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "stefanprodan",
			Repo:        "timoni",
			Name:        "timoni",
			Description: "A package manager for Kubernetes powered by CUE.",
			BinaryTemplate: `
				{{$arch := .Arch}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "amd64"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString := ""}}
				{{ if HasPrefix .OS "ming" -}}
				{{$osString = "windows"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$osString = "darwin"}}
				{{- end -}}

				{{$ext := ".tar.gz"}}
				{{ if HasPrefix .OS "ming" -}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osString}}_{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "FairwindsOps",
			Repo:        "polaris",
			Name:        "polaris",
			Description: "Run checks to ensure Kubernetes pods and controllers are configured using best practices.",
			BinaryTemplate: `
				{{$arch := "amd64"}}
				{{if eq .Arch "armv7l" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString:= .OS}}
				{{ if HasPrefix .OS "darwin" -}}
				{{$osString = "darwin"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "linux"}}
				{{- end -}}
				{{$ext := ".tar.gz"}}
				{{.Name}}_{{ .VersionNumber }}_{{$osString}}_{{$arch}}{{$ext}}`,
		})
	tools = append(tools,
		Tool{
			Owner:           "influxdata",
			Repo:            "influx-cli",
			Name:            "influx",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "InfluxDB's command line interface (influx) is an interactive shell for the HTTP API.",
			URLTemplate: `{{$arch := .Arch}}
		{{ if eq .Arch "x86_64" -}}
		{{$arch = "amd64"}}
		{{- else if eq .Arch "aarch64" -}}
		{{$arch = "arm64"}}
		{{- end -}}

		{{$ext := ".tar.gz"}}
		{{ if HasPrefix .OS "ming" -}}
		{{$ext = ".zip"}}
		{{- end -}}

				https://dl.influxdata.com/influxdb/releases/influxdb2-client-{{.VersionNumber}}-{{.OS}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "argoproj-labs",
			Repo:        "argocd-autopilot",
			Name:        "argocd-autopilot",
			Description: "An opinionated way of installing Argo-CD and managing GitOps repositories.",
			URLTemplate: `
{{$arch := ""}}
{{- if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- else if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}

{{$osString := ""}}
{{ if HasPrefix .OS "ming" -}}
{{$osString = "windows"}}
{{- else if eq .OS "linux" -}}
{{$osString = "linux"}}
{{- else if eq .OS "darwin" -}}
{{$osString = "darwin"}}
{{- end -}}
{{$ext := ".tar.gz"}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-{{$osString}}-{{$arch}}{{$ext}}
`,
			BinaryTemplate: `
{{$arch := ""}}
{{- if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- else if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}

{{$osString := ""}}
{{ if HasPrefix .OS "ming" -}}
{{$osString = "windows"}}
{{- else if eq .OS "linux" -}}
{{$osString = "linux"}}
{{- else if eq .OS "darwin" -}}
{{$osString = "darwin"}}
{{- end -}}
{{.Name}}-{{$osString}}-{{$arch}}
`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "FairwindsOps",
			Repo:        "nova",
			Name:        "nova",
			Description: "Find outdated or deprecated Helm charts running in your cluster.",
			// Pinned to v3.12.5, transient: v3.13.0 (latest) ships no binaries,
			// only source archives. Upstream issue FairwindsOps/nova#506
			// https://github.com/FairwindsOps/nova/issues/506
			// Unpin once binaries are restored.
			Version: "v3.12.5",
			BinaryTemplate: `
				{{$arch := "amd64"}}
				{{if eq .Arch "armv7l" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString:= .OS}}
				{{ if HasPrefix .OS "darwin" -}}
				{{$osString = "darwin"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "linux"}}
				{{- end -}}
				{{$ext := ".tar.gz"}}

				{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osString}}_{{$arch}}{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "FairwindsOps",
			Repo:        "pluto",
			Name:        "pluto",
			Description: "Find deprecated Kubernetes apiVersions in code repositories and helm releases.",
			BinaryTemplate: `
				{{$arch := "amd64"}}
				{{if eq .Arch "armv7l" -}}
				{{$arch = "armv7"}}
				{{- else if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "arm64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$osString:= .OS}}
				{{ if HasPrefix .OS "darwin" -}}
				{{$osString = "darwin"}}
				{{- else if eq .OS "linux" -}}
				{{$osString = "linux"}}
				{{- end -}}
				{{$ext := ".tar.gz"}}

				{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osString}}_{{$arch}}{{$ext}}
				`,
		})

	// johanhaleby/kubetail is a raw script rather than a release binary.
	// Its download URL needs a tag, so leave this version pinned.
	tools = append(tools,
		Tool{
			Owner:       "johanhaleby",
			Repo:        "kubetail",
			Name:        "kubetail",
			Version:     "1.6.13",
			Description: "Bash script to tail Kubernetes logs from multiple pods at the same time.",
			URLTemplate: `https://raw.githubusercontent.com/{{.Owner}}/{{.Repo}}/{{.Version}}/{{.Name}}`,
		})

	tools = append(tools,
		Tool{

			Owner:       "squat",
			Repo:        "kilo",
			Name:        "kgctl",
			Description: "A CLI to manage Kilo, a multi-cloud network overlay built on WireGuard and designed for Kubernetes.",
			BinaryTemplate: `
{{$os := .OS}}
{{ if HasPrefix .OS "ming" -}}
{{$os = "windows"}}
{{- end -}}
{{$arch := "amd64"}}
{{ if eq .Arch "armv7l" -}}
{{$arch = "arm"}}
{{- else if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- end -}}
{{.Name}}-{{$os}}-{{$arch}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "getporter",
			Repo:        "porter",
			Name:        "porter",
			Description: "With Porter you can package your application artifact, tools, etc. as a bundle that can distribute and install.",
			BinaryTemplate: `
			{{ $ext := "" }}
			{{ $osStr := "linux" }}
			{{ if HasPrefix .OS "ming" -}}
			{{	$osStr = "windows" }}
			{{ $ext = ".exe" }}
			{{- else if eq .OS "darwin" -}}
			{{  $osStr = "darwin" }}
			{{- end -}}

			{{ $archStr := "amd64" }}
			{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{ $archStr = "arm64" }}
			{{- end -}}
			{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		})
	tools = append(tools,
		Tool{
			Owner:       "k0sproject",
			Repo:        "k0s",
			Name:        "k0s",
			Description: "Zero Friction Kubernetes",
			BinaryTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- end -}}
			{{.Name}}-{{.Version}}-{{$arch}}
			`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "k0sproject",
			Repo:        "k0sctl",
			Name:        "k0sctl",
			Description: "A bootstrapping and management tool for k0s clusters",
			BinaryTemplate: `{{$arch := "amd64"}}
	{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
	{{$arch = "arm64"}}
	{{- else if eq .Arch "armv7l" -}}
	{{$arch = "arm"}}
	{{- end -}}

	{{$os := .OS}}
	{{$ext := ""}}

	{{ if HasPrefix .OS "ming" -}}
	{{$os = "win"}}
	{{$ext = ".exe"}}
	{{- end -}}

	{{.Name}}-{{$os}}-{{$arch}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "equinix",
			Repo:        "metal-cli",
			Name:        "metal",
			Description: "Official Equinix Metal CLI",
			BinaryTemplate: `{{ $ext := "" }}
				{{ $osStr := "linux" }}
				{{ if HasPrefix .OS "ming" -}}
				{{	$osStr = "windows" }}
				{{ $ext = ".exe" }}
				{{- else if eq .OS "darwin" -}}
				{{  $osStr = "darwin" }}
				{{- end -}}

				{{ $archStr := "amd64" }}
				{{- if eq .Arch "armv6l" -}}
				{{ $archStr = "armv6" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $archStr = "armv7" }}
				{{- else if eq .Arch "aarch64" -}}
				{{ $archStr = "arm64" }}
				{{- end -}}
				{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "sigstore",
			Repo:        "cosign",
			Name:        "cosign",
			Description: "Container Signing, Verification and Storage in an OCI registry.",
			BinaryTemplate: `{{ $ext := "" }}
				{{ $osStr := "linux" }}
				{{ if HasPrefix .OS "ming" -}}
				{{ $osStr = "windows" }}
				{{ $ext = ".exe" }}
				{{- else if eq .OS "darwin" -}}
				{{  $osStr = "darwin" }}
				{{- end -}}

				{{ $archStr := "amd64" }}

				{{- if eq .Arch "armv6l" -}}
				{{ $archStr = "arm" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $archStr = "arm" }}
				{{- else if eq .Arch "aarch64" -}}
				{{ $archStr = "arm64" }}
				{{- end -}}

				{{.Version}}/{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner: "sigstore",
			Repo:  "rekor",
			Name:  "rekor-cli",

			Description: "Secure Supply Chain - Transparency Log",
			BinaryTemplate: `{{ $ext := "" }}
			{{ $osStr := "linux" }}
			{{ if HasPrefix .OS "ming" -}}
			{{ $osStr = "windows" }}
			{{ $ext = ".exe" }}
			{{- else if eq .OS "darwin" -}}
			{{  $osStr = "darwin" }}
			{{- end -}}

			{{ $archStr := "amd64" }}

			{{- if eq .Arch "armv6l" -}}
			{{ $archStr = "arm" }}
			{{- else if eq .Arch "armv7l" -}}
			{{ $archStr = "arm" }}
			{{- else if eq .Arch "aarch64" -}}
			{{ $archStr = "arm64" }}
			{{- end -}}

			{{.Version}}/{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "terraform-linters",
			Repo:        "tflint",
			Name:        "tflint",
			Description: "A Pluggable Terraform Linter.",
			BinaryTemplate: `
			{{ $ext := ".zip" }}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$osStr = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{$archStr := .Arch}}
			{{- if eq .Arch "x86_64" -}}
			{{$archStr = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$archStr = "arm64"}}
			{{- end -}}

			{{.Name}}_{{$osStr}}_{{$archStr}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "aquasecurity",
			Repo:        "tfsec",
			Name:        "tfsec",
			Description: "Security scanner for your Terraform code",
			BinaryTemplate: `{{ $ext := "" }}
				{{ $osStr := "linux" }}
				{{ if HasPrefix .OS "ming" -}}
				{{	$osStr = "windows" }}
				{{ $ext = ".exe" }}
				{{- else if eq .OS "darwin" -}}
				{{  $osStr = "darwin" }}
				{{- end -}}

				{{ $archStr := "amd64" }}
				{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{ $archStr = "arm64" }}
				{{- end -}}
				{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:           "wagoodman",
			Repo:            "dive",
			Name:            "dive",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "A tool for exploring each layer in a docker image",
			BinaryTemplate: `
							{{$os := .OS}}
							{{$arch := .Arch}}
							{{$ext := ".tar.gz"}}

							{{- if HasPrefix .OS "ming" -}}
								{{$os = "windows"}}
								{{$ext = ".zip"}}
							{{- end -}}

							{{- if eq .Arch "x86_64" -}}
		                        {{$arch = "amd64"}}
							{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
								{{$arch = "arm64"}}
							{{- end -}}

			{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}{{$ext}}`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "goreleaser",
			Repo:        "goreleaser",
			Name:        "goreleaser",
			Description: "Deliver Go binaries as fast and easily as possible",
			BinaryTemplate: `
		{{$osStr := ""}}
		{{ if HasPrefix .OS "ming" -}}
		{{$osStr = "Windows"}}
		{{- else if eq .OS "linux" -}}
		{{$osStr = "Linux"}}
		{{- else if eq .OS "darwin" -}}
		{{$osStr = "Darwin"}}
		{{- end -}}

		{{$archStr := ""}}
		{{- if eq .Arch "x86_64" -}}
		{{$archStr = "x86_64"}}
		{{- else if eq .Arch "aarch64" -}}
        {{$archStr = "arm64"}}
		{{- end -}}

		{{$archiveStr := ""}}
		{{ if HasPrefix .OS "ming" -}}
		{{$archiveStr = "zip"}}
		{{- else -}}
		{{$archiveStr = "tar.gz"}}
		{{- end -}}

		{{.Name}}_{{$osStr}}_{{$archStr}}.{{$archiveStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "kubescape",
			Repo:            "kubescape",
			Name:            "kubescape",
			Description:     "kubescape is the first tool for testing if Kubernetes is deployed securely as defined in Kubernetes Hardening Guidance by NSA and CISA",
			VersionStrategy: GitHubVersionStrategy,
			BinaryTemplate: `
								{{$arch := "amd64"}}
								{{$osStr := .OS }}
								{{$ext := ""}}
	
								{{if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
									{{$arch = "arm64"}}
								{{- else if eq .Arch "x86_64" -}}
									{{$arch = "amd64"}}
								{{- end -}}
	
								{{ if HasPrefix .OS "ming" -}}
									{{$osStr = "windows"}}
									{{$ext = ".exe"}}
								{{- end -}}
	
								{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}{{$ext}}`,
		})
	tools = append(tools,
		Tool{
			Owner:       "operator-framework",
			Repo:        "operator-sdk",
			Name:        "operator-sdk",
			Description: "Operator SDK is a tool for scaffolding and generating code for building Kubernetes operators",
			BinaryTemplate: `{{$arch := "amd64"}}

{{if eq .Arch "aarch64" -}}
{{$arch = "arm64"}}
{{- else if eq .Arch "x86_64" -}}
{{$arch = "amd64"}}
{{- end -}}

{{$os := .OS}}

{{- if eq .OS "darwin" -}}
{{$os = "darwin"}}
{{- end -}}

{{.Version}}/{{.Name}}_{{$os}}_{{$arch}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "cluster-api",
			Name:        "clusterctl",
			Description: "The clusterctl CLI tool handles the lifecycle of a Cluster API management cluster",
			BinaryTemplate: `{{ $ext := "" }}
			{{ $osStr := "linux" }}
			{{ if HasPrefix .OS "ming" -}}
			{{ $osStr = "windows" }}
			{{ $ext = ".exe" }}
			{{- else if eq .OS "darwin" -}}
			{{ $osStr = "darwin" }}
			{{- end -}}

			{{ $archStr := "amd64" }}
			{{- if eq .Arch "aarch64" -}}
			{{ $archStr = "arm64" }}
			{{- end -}}
			{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "loft-sh",
			Repo:        "vcluster",
			Name:        "vcluster",
			Description: "Create fully functional virtual Kubernetes clusters - Each vcluster runs inside a namespace of the underlying k8s cluster.",
			BinaryTemplate: `{{ $ext := "" }}
			{{ $osStr := "linux" }}
			{{ if HasPrefix .OS "ming" -}}
            {{ $osStr = "windows" }}
			{{ $ext = ".exe" }}
			{{- else if eq .OS "darwin" -}}
			{{  $osStr = "darwin" }}
			{{- end -}}

			{{ $archStr := "amd64" }}
            {{- if eq .Arch "x86_64" -}}
            {{ $archStr = "amd64" }}
			{{- else if eq .Arch "aarch64" -}}
			{{ $archStr = "arm64" }}
			{{- end -}}
			{{.Name}}-{{$osStr}}-{{$archStr}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "guumaster",
			Repo:        "hostctl",
			Name:        "hostctl",
			Description: "Dev tool to manage /etc/hosts like a pro!",
			BinaryTemplate: `
			{{ $osStr := "" }}
			{{ $archStr := "" }}
			{{ $extStr := ".tar.gz" }}

			{{ if HasPrefix .OS "ming" -}}
			{{ $osStr = "windows" }}
			{{ $extStr = ".zip" }}
			{{- else if eq .OS "linux" -}}
			{{ $osStr = "linux" }}
			{{- else if eq .OS "darwin" -}}
			{{ $osStr = "macOS" }}
			{{- end -}}

			{{- if eq .Arch "x86_64" -}}
			{{ $archStr = "64-bit" }}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{ $archStr = "arm64" }}
			{{- end -}}

			{{ .Name }}_{{ .VersionNumber }}_{{ $osStr }}_{{ $archStr }}{{ $extStr }}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "sunny0826",
			Repo:        "kubecm",
			Name:        "kubecm",
			Description: "Easier management of kubeconfig. ",
			BinaryTemplate: `
			{{ $osStr := "" }}
			{{ $archStr := "" }}
			{{ $extStr := ".tar.gz" }}

			{{ if HasPrefix .OS "ming" -}}
			{{ $osStr = "Windows" }}
			{{- else if eq .OS "linux" -}}
			{{ $osStr = "Linux" }}
			{{- else if eq .OS "darwin" -}}
			{{ $osStr = "Darwin" }}
			{{- end -}}

			{{- if eq .Arch "x86_64" -}}
			{{ $archStr = "x86_64" }}
			{{- else if eq .Arch "aarch64" -}}
			{{ $archStr = "arm64" }}
			{{- end -}}

			{{.Version}}/{{.Name}}_{{.Version}}_{{$osStr}}_{{$archStr}}{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "FiloSottile",
			Repo:        "mkcert",
			Name:        "mkcert",
			Description: "A simple zero-config tool to make locally trusted development certificates with any names you'd like.",
			BinaryTemplate: `
				{{ $osStr := "" }}
				{{ $archStr := "" }}
				{{$archiveStr := ""}}
				{{- if HasPrefix .OS "ming" -}}
				{{$archiveStr = ".exe"}}
				{{- else -}}
				{{$archiveStr = ""}}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{ $osStr = "windows" }}
				{{- else if eq .OS "linux" -}}
				{{ $osStr = "linux" }}
				{{- else if eq .OS "darwin" -}}
				{{ $osStr = "darwin" }}
				{{- end -}}

				{{- if eq .Arch "x86_64" -}}
				{{ $archStr = "amd64" }}
				{{- else if eq .Arch "aarch64" -}}
				{{ $archStr = "arm64" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $archStr = "arm" }}
				{{- end -}}

				{{.Version}}/{{.Name}}-v{{.VersionNumber}}-{{$osStr}}-{{$archStr}}{{$archiveStr}}`,
		})
	tools = append(tools,
		Tool{
			Owner:       "getsops",
			Repo:        "sops",
			Name:        "sops",
			Description: "Simple and flexible tool for managing secrets",
			BinaryTemplate: `
			{{ $archStr := "" }}

			{{- if eq .Arch "x86_64" -}}
			{{ $archStr = "amd64" }}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{ $archStr = "arm64" }}
			{{- end -}}

			{{- if HasPrefix .OS "ming" -}}
			{{ .Name }}-{{ .Version }}.exe
			{{- else -}}
			{{ .Name }}-{{ .Version }}.{{ .OS }}.{{ $archStr }}
			{{- end -}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "dagger",
			Repo:        "dagger",
			Name:        "dagger",
			Description: "A portable devkit for CI/CD pipelines.",
			URLTemplate: `
	{{ $ext := ".tar.gz"}}
	{{- if HasPrefix .OS "ming" -}}
	{{ $ext = ".zip"}}
	{{- end -}}

	{{ $os := .OS }}
	{{- if HasPrefix .OS "ming" -}}
	{{ $os = "windows" }}
	{{- end -}}

	{{ $arch := .Arch }}
	{{- if eq .Arch "x86_64" -}}
	{{ $arch = "amd64" }}
	{{- else if eq .Arch "aarch64" -}}
	{{ $arch = "arm64" }}
	{{- end -}}

	https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/dagger_{{.Version}}_{{$os}}_{{$arch}}{{$ext}}`,
			BinaryTemplate: `
			{{ $name := "dagger" }}

			{{ $os := .OS }}
			{{- if HasPrefix .OS "ming" -}}
			{{ $name = "dagger.exe" }}
			{{- end -}}

			{{$name}}
	`})

	tools = append(tools,
		Tool{
			Owner:           "kumahq",
			Repo:            "kuma",
			Name:            "kumactl",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "kumactl is a CLI to interact with Kuma and its data",
			URLTemplate: `
			{{$osStr := ""}}
			{{$archStr := ""}}
			{{- if HasPrefix .OS "linux" -}}
			{{$osStr = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$osStr = "darwin"}}
			{{- end -}}

			{{- if eq .Arch "x86_64" -}}
			{{$archStr = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$archStr = "arm64"}}
			{{- else -}}
			{{$archStr = .Arch}}
			{{- end -}}
			https://packages.konghq.com/public/kuma-binaries-release/raw/names/{{.Repo}}-{{$osStr}}-{{$archStr}}/versions/{{.VersionNumber}}/{{.Repo}}-{{.VersionNumber}}-{{$osStr}}-{{$archStr}}.tar.gz`,
			BinaryTemplate: `{{.Name}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "jandedobbeleer",
			Repo:        "oh-my-posh",
			Name:        "oh-my-posh",
			Description: "A prompt theme engine for any shell that can display kubernetes information.",
			BinaryTemplate: `{{ $ext := "" }}
			{{ $osStr := "linux" }}
			{{ if HasPrefix .OS "ming" -}}
			{{ $osStr = "windows" }}
			{{ $ext = ".exe" }}
			{{- else if eq .OS "darwin" -}}
			{{  $osStr = "darwin" }}
			{{- end -}}

			{{ $archStr := "amd64" }}

			{{- if eq .Arch "armv6l" -}}
			{{ $archStr = "arm" }}
			{{- else if eq .Arch "armv7l" -}}
			{{ $archStr = "arm" }}
			{{- else if eq .Arch "aarch64" -}}
			{{ $archStr = "arm64" }}
			{{- end -}}

			posh-{{$osStr}}-{{$archStr}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "caddyserver",
			Repo:        "caddy",
			Name:        "caddy",
			Description: "Caddy is an extensible server platform that uses TLS by default",
			URLTemplate: `
			{{ $os := "linux" }}
			{{ $arch := "amd64" }}
			{{ $ext := "tar.gz" }}

			{{- if eq .Arch "aarch64" -}}
			{{ $arch = "arm64" }}
			{{- else if eq .Arch "arm64" -}}
			{{ $arch = "arm64" }}
			{{- else if eq .Arch "armv7l" -}}
			{{ $arch = "armv7" }}
			{{- else if eq .Arch "armv6l" -}}
			{{ $arch = "armv6" }}
			{{- end -}}

			{{ if HasPrefix .OS "ming" -}}
			{{ $os = "windows" }}
			{{ $ext = "zip" }}
			{{- else if eq .OS "darwin" -}}
			{{  $os = "mac" }}
			{{- end -}}

			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{ .Version }}/{{ .Name }}_{{ .VersionNumber }}_{{ $os }}_{{ $arch }}.{{ $ext }}
			`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}
			`,
		},
	)

	tools = append(tools,
		Tool{
			Owner:       "nats-io",
			Repo:        "nats-server",
			Name:        "nats-server",
			Description: "Cloud native message bus and queue server",
			BinaryTemplate: `
				{{ $archStr := "" }}
				{{ $osStr := "linux" }}
				 {{ $ext := "tar.gz" }}

				{{ if HasPrefix .OS "ming" -}}
				{{ $osStr = "windows" }}
				 {{ $ext = "zip" }}
				{{- else if eq .OS "darwin" -}}
				{{ $osStr = "darwin" }}
				{{- end -}}

				{{- if eq .Arch "x86_64" -}}
				{{ $archStr = "amd64" }}
				{{- else if eq .Arch "aarch64" -}}
				{{ $archStr = "arm64" }}
				{{- else if eq .Arch "arm64" -}}
				{{ $archStr = "arm64" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $archStr = "arm7" }}
				{{- end -}}

				{{ .Name }}-{{ .Version }}-{{ $osStr }}-{{ $archStr }}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cilium",
			Repo:        "cilium-cli",
			Name:        "cilium",
			Description: "CLI to install, manage & troubleshoot Kubernetes clusters running Cilium.",
			URLTemplate: `
			{{$arch := ""}}
			{{$extStr := "tar.gz"}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$os := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-{{$os}}-{{$arch}}.{{$extStr}}`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "junegunn",
			Repo:        "fzf",
			Name:        "fzf",
			Description: "General-purpose command-line fuzzy finder",
			BinaryTemplate: `
				{{ $osStr := "linux" }}
				{{ $ext := ".tar.gz" }}
				{{ if HasPrefix .OS "ming" -}}
				{{ $osStr = "windows" }}
				{{ $ext = ".zip" }}
				{{- else if eq .OS "darwin" -}}
				{{  $osStr = "darwin" }}
				{{ $ext = ".zip" }}
				{{- end -}}
				{{ $archStr := "amd64" }}
				{{- if eq .Arch "armv6l" -}}
				{{ $archStr = "armv6" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $archStr = "armv7" }}
				{{- else if eq .Arch "arm64" -}}
				{{ $archStr = "arm64" }}
				{{- else if eq .Arch "aarch64" -}}
				{{ $archStr = "arm64" }}
				{{- end -}}
				{{.Name}}-{{.VersionNumber}}-{{$osStr}}_{{$archStr}}{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cilium",
			Repo:        "hubble",
			Name:        "hubble",
			Description: "CLI for network, service & security observability for Kubernetes clusters running Cilium.",
			URLTemplate: `
			{{$arch := ""}}
			{{$extStr := "tar.gz"}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{$os := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-{{$os}}-{{$arch}}.{{$extStr}}`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "hairyhenderson",
			Repo:        "gomplate",
			Name:        "gomplate",
			Description: "A flexible commandline tool for template rendering. Supports lots of local and remote datasources.",
			URLTemplate: `
				{{ $os := "linux" }}
				{{ $arch := "amd64" }}
				{{ $ext := "" }}

				{{- if eq .Arch "aarch64" -}}
				{{ $arch = "arm64" }}
				{{- else if eq .Arch "arm64" -}}
				{{ $arch = "arm64" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $arch = "armv7" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{ $os = "windows" }}
				{{ $ext = ".exe" }}
				{{- else if eq .OS "darwin" -}}
				{{  $os = "darwin" }}
				{{- end -}}

				https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{ .Version }}/{{ .Name }}_{{ $os }}-{{ $arch }}{{ $ext }}
				`,
			BinaryTemplate: `
				{{ if HasPrefix .OS "ming" -}}
				{{ .Name }}.exe
				{{- else -}}
				{{ .Name }}
				{{- end -}}
				`,
		})

	tools = append(tools,
		Tool{
			Name:        "just",
			Owner:       "casey",
			Repo:        "just",
			Description: "Just a command runner",
			URLTemplate: `
				{{ $os := "unknown-linux" }}
				{{ $arch := "x86_64" }}
				{{ $ext := "-musl.tar.gz" }}

				{{- if eq .Arch "aarch64" -}}
				{{ $arch = "aarch64" }}
				{{- else if eq .Arch "arm64" -}}
				{{ $arch = "aarch64" }}
				{{- else if eq .Arch "armv7l" -}}
				{{ $arch = "armv7" }}
				{{ $ext = "-musleabihf.tar.gz" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{ $os = "pc-windows" }}
				{{ $ext = "-msvc.zip" }}
				{{- else if eq .OS "darwin" -}}
				{{  $os = "apple-darwin" }}
				{{ $ext = ".tar.gz" }}
				{{- end -}}
			https://github.com/{{ .Owner }}/{{ .Repo }}/releases/download/{{ .VersionNumber }}/{{ .Name }}-{{ .VersionNumber }}-{{ $arch }}-{{ $os }}{{ $ext }}
			`,
			BinaryTemplate: `
			{{- if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "prometheus",
			Repo:        "prometheus",
			Name:        "promtool",
			Description: "Prometheus rule tester and debugging utility",
			URLTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{ $arch = "armv7" }}
			{{- end -}}

			{{$os := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Repo}}-{{.VersionNumber}}.{{$os}}-{{$arch}}.tar.gz`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "prometheus",
			Repo:        "node_exporter",
			Name:        "node_exporter",
			Description: "Prometheus exporter for monitoring server metrics",
			URLTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{ $arch = "armv7" }}
			{{- end -}}

			{{$os := ""}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- else if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Repo}}-{{.VersionNumber}}.{{$os}}-{{$arch}}.tar.gz`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "siderolabs",
			Repo:        "talos",
			Name:        "talosctl",
			Description: "The command-line tool for managing Talos Linux OS.",
			URLTemplate: `
					{{ $os := "linux" }}
					{{ $arch := "amd64" }}
					{{ $ext := "" }}
					{{- if eq .Arch "aarch64" -}}
					{{ $arch = "arm64" }}
					{{- else if eq .Arch "arm64" -}}
					{{ $arch = "arm64" }}
					{{- else if eq .Arch "armv7l" -}}
					{{ $arch = "armv7" }}
					{{- end -}}
					{{ if HasPrefix .OS "ming" -}}
					{{ $os = "windows" }}
					{{ $ext = ".exe" }}
					{{- else if eq .OS "darwin" -}}
					{{  $os = "darwin" }}
					{{- end -}}
					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{ .Version }}/{{ .Name }}-{{ $os }}-{{ $arch }}{{ $ext }}
						`,
			BinaryTemplate: `
					{{ if HasPrefix .OS "ming" -}}
					{{ .Name }}.exe
					{{- else -}}
					{{ .Name }}
					{{- end -}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "tenable",
			Repo:        "terrascan",
			Name:        "terrascan",
			Description: "Detect compliance and security violations across Infrastructure as Code.",
			BinaryTemplate: `
						{{$osStr := ""}}
						{{ if HasPrefix .OS "ming" -}}
						{{$osStr = "Windows"}}
						{{- else if eq .OS "linux" -}}
						{{$osStr = "Linux"}}
						{{- else if eq .OS "darwin" -}}
						{{$osStr = "Darwin"}}
						{{- end -}}
						{{$archStr := .Arch}}
						{{- if eq .Arch "aarch64" -}}
						{{$archStr = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
						{{$archStr = "x86_64"}}
						{{- end -}}
						{{.Name}}_{{slice .Version 1}}_{{$osStr}}_{{$archStr}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "golangci",
			Repo:        "golangci-lint",
			Name:        "golangci-lint",
			Description: "Go linters aggregator.",
			BinaryTemplate: `
							{{$os := ""}}
							{{ if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{- else if eq .OS "linux" -}}
							{{$os = "linux"}}
							{{- else if eq .OS "darwin" -}}
							{{$os = "darwin"}}
							{{- end -}}
							{{$arch := .Arch}}
							{{- if eq .Arch "x86_64" -}}
							{{$arch = "amd64"}}
							{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$arch = "arm64"}}
							{{- else if eq .Arch "armv7l" -}}
							{{$arch = "armv7"}}
							{{- end -}}
							{{.Name}}-{{.VersionNumber}}-{{$os}}-{{$arch}}.tar.gz`,
		})

	tools = append(tools,
		Tool{
			Owner:       "oven-sh",
			Repo:        "bun",
			Name:        "bun",
			Description: "Bun is an incredibly fast JavaScript runtime, bundler, transpiler, and package manager – all in one.",
			BinaryTemplate: `
							{{$arch := .Arch}}
							{{- if eq .Arch "x86_64" -}}
							{{$arch = "x64"}}
							{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
							{{$arch = "aarch64"}}
							{{- end -}}
							{{.Name}}-{{ .OS }}-{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:       "jesseduffield",
			Repo:        "lazygit",
			Name:        "lazygit",
			Description: "A simple terminal UI for git commands.",
			BinaryTemplate: `
								{{$os := ""}}
								{{$ext := "tar.gz" }}
								{{ if HasPrefix .OS "ming" -}}
								{{$os = "Windows"}}
								{{$ext = "zip" }}
								{{- else if eq .OS "linux" -}}
								{{$os = "Linux"}}
								{{- else if eq .OS "darwin" -}}
								{{$os = "Darwin"}}
								{{- end -}}

								{{$arch := .Arch}}
								{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
								{{$arch = "x86_64"}}
								{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
								{{$arch = "arm64"}}
								{{- end -}}
								{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "redpanda-data",
			Repo:        "redpanda",
			Name:        "rpk",
			Description: "Kafka compatible streaming platform for mission critical workloads.",
			BinaryTemplate: `
			{{$os := ""}}
			{{$arch := ""}}
			{{- if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- end -}}

			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- end -}}

			{{.Name}}-{{$os}}-{{$arch}}.zip
			`,
		})

	tools = append(tools,
		Tool{
			Owner:           "hashicorp",
			Repo:            "vault",
			Name:            "vault",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "A tool for secrets management, encryption as a service, and privileged access management.",
			URLTemplate: `
			{{$arch := ""}}
			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if eq .Arch "arm64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "arm"}}
			{{- end -}}

			{{$os := .OS}}
			{{ if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{- end -}}

			https://releases.hashicorp.com/{{.Name}}/{{.VersionNumber}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:       "helm",
			Repo:        "chart-releaser",
			Name:        "cr",
			Description: "Hosting Helm Charts via GitHub Pages and Releases",
			URLTemplate: `
			{{$os := ""}}
			{{$arch := ""}}
			{{$ext := ".tar.gz"}}
			{{- if eq .OS "linux" -}}
			{{$os = "linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "darwin"}}
			{{- else if HasPrefix .OS "ming" -}}
			{{$os = "windows"}}
			{{$ext = ".zip"}}
			{{- end -}}

			{{- if eq .Arch "x86_64" -}}
			{{$arch = "amd64"}}
			{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
			{{$arch = "arm64"}}
			{{- else if eq .Arch "armv7l" -}}
			{{$arch = "armv7"}}
			{{- end -}}
			https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Repo}}_{{.VersionNumber}}_{{$os}}_{{$arch}}{{$ext}}
			`,
			BinaryTemplate: `
			{{ if HasPrefix .OS "ming" -}}
			{{ .Name }}.exe
			{{- else -}}
			{{ .Name }}
			{{- end -}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "hadolint",
			Repo:        "hadolint",
			Name:        "hadolint",
			Description: "A smarter Dockerfile linter that helps you build best practice Docker images",
			BinaryTemplate: `
			{{$os := ""}}
			{{$arch := .Arch}}
			{{$ext := ""}}
			{{- if eq .OS "linux" -}}
			{{$os = "Linux"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "Darwin"}}
			{{- else if HasPrefix .OS "ming" -}}
			{{$os = "Windows"}}
			{{$ext = ".exe"}}
			{{- end -}}

			{{- if eq .Arch "aarch64" -}}
			{{$arch = "arm64"}}
			{{- end -}}
			{{.Name}}-{{$os}}-{{$arch}}{{$ext}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "coreos",
			Repo:        "butane",
			Name:        "butane",
			Description: "Translates human readable Butane Configs into machine readable Ignition Configs",
			BinaryTemplate: `
			{{$os := ""}}
			{{$ext := ""}}
			{{$arch := .Arch}}
			{{- if eq .OS "linux" -}}
			{{$os = "unknown-linux-gnu"}}
			{{- else if eq .OS "darwin" -}}
			{{$os = "apple-darwin"}}
			{{- else if HasPrefix .OS "ming" -}}
			{{$os = "pc-windows-gnu"}}
			{{$ext = ".exe"}}
			{{- end -}}

			{{- if eq .Arch "arm64" -}}
			{{$arch = "aarch64"}}
			{{- end -}}
			{{.Name}}-{{$arch}}-{{$os}}{{$ext}}
			`,
		})

	tools = append(tools,
		Tool{
			Owner:       "superfly",
			Repo:        "flyctl",
			Name:        "flyctl",
			Description: "Command line tools for fly.io services",
			URLTemplate: `
				{{$os := ""}}
				{{$arch := .Arch}}
				{{$ext := ".tar.gz"}}

				{{- if eq .OS "linux" -}}
				{{$os = "Linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$os = "macOS"}}
				{{- else if HasPrefix .OS "ming" -}}
				{{$os = "Windows"}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{- if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- end -}}

				https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Repo}}_{{.VersionNumber}}_{{$os}}_{{$arch}}{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "yannh",
			Repo:        "kubeconform",
			Name:        "kubeconform",
			Description: "A FAST Kubernetes manifests validator, with support for Custom Resources",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := ".tar.gz"}}
				{{- if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$ext = ".zip"}}
				{{- end -}}

				{{$arch := .Arch}}
				{{- if eq .Arch "x86_64" -}}
				{{$arch = "amd64"}}
				{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{.Name}}-{{$os}}-{{$arch}}{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "stackrox",
			Repo:        "kube-linter",
			Name:        "kube-linter",
			Description: "KubeLinter is a static analysis tool that checks Kubernetes YAML files and Helm charts to ensure the applications represented in them adhere to best practices.",
			BinaryTemplate: `
				{{$os := ""}}
				{{$ext := ""}}

				{{ if HasPrefix .OS "ming" -}}
				{{$ext = ".exe"}}
				{{- else if eq .OS "linux" -}}
				{{$os = "-linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$os = "-darwin"}}
				{{- end -}}

				{{.Name}}{{$os}}{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "open-policy-agent",
			Repo:        "conftest",
			Name:        "conftest",
			Description: "Write tests against structured configuration data using the Open Policy Agent Rego query language",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := "tar.gz"}}

				{{$arch := .Arch}}
				{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "Windows"}}
				{{$ext = "zip"}}
				{{- else if eq .OS "linux" -}}
				{{$os = "Linux"}}
				{{- else if eq .OS "darwin" -}}
				{{$os = "Darwin"}}
				{{- end -}}

				{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "instrumenta",
			Repo:        "kubeval",
			Name:        "kubeval",
			Description: "Validate your Kubernetes configuration files, supports multiple Kubernetes versions",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := "tar.gz"}}

				{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
				{{$arch = "amd64"}}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$ext = "zip"}}
				{{- else if eq .OS "darwin" -}}
				{{$os = "darwin"}}
				{{- else -}}
				{{$os = "linux"}}
				{{- end -}}

				{{.Name}}-{{$os}}-{{$arch}}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "sachaos",
			Repo:        "viddy",
			Name:        "viddy",
			Description: "A modern watch command. Time machine and pager etc.",
			BinaryTemplate: `
					{{$arch := .Arch}}
					{{$ext := "tar.gz"}}

					{{$arch := .Arch}}
					{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
					{{$arch = "arm64"}}
					{{- end -}}

					{{$osStr := .OS}}
					{{ if HasPrefix .OS "ming" -}}
						{{$osStr = "windows"}}
					{{- else if eq .OS "darwin" -}}
						{{$osStr = "macos"}}
					{{- end -}}

					{{.Name}}-{{.Version}}-{{$osStr}}-{{$arch}}.{{$ext}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "temporalio",
			Repo:        "cli",
			Name:        "temporal",
			Description: "Temporal CLI.",
			BinaryTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := "tar.gz"}}

						{{$arch := .Arch}}
						{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
						{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
						{{ $arch = "amd64" }}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = "zip"}}
						{{- end -}}

						{{.Name}}_cli_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:       "sharkdp",
			Repo:        "fd",
			Name:        "fd",
			Description: "A simple, fast and user-friendly alternative to find.",
			URLTemplate: `{{ $os := "" }}
{{ $arch := "" }}
{{ $ext := ".tar.gz" }}

{{- if HasPrefix .OS "ming" -}}
{{ $os = "pc-windows-msvc" }}
{{ $ext = ".zip" }}
{{- else if eq .OS "darwin" -}}
{{ $os = "apple-darwin" }}
{{- else if eq .OS "linux" -}}
{{ $os = "unknown-linux-musl" }}
{{- end }}

{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
{{ $arch = "aarch64" }}
{{- else if eq .Arch "x86_64" -}}
{{ $arch = "x86_64" }}
{{- end }}

https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-v{{.VersionNumber}}-{{$arch}}-{{$os}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "firecracker-microvm",
			Repo:           "firectl",
			Name:           "firectl",
			Description:    "Command-line tool that lets you run arbitrary Firecracker MicroVMs",
			BinaryTemplate: `{{.Name}}-{{.Version}}`,
		})

	// grafana-agent repo moved from grafana/agent to grafana-cold-storage/agent.
	// v0.44.3 (latest) has no binaries, only source archives, so pinned at v0.44.2.
	tools = append(tools,
		Tool{
			Owner:       "grafana-cold-storage",
			Repo:        "agent",
			Name:        "grafana-agent",
			Version:     "v0.44.2",
			Description: "Grafana Agent is a telemetry collector for sending metrics, logs, and trace data to the opinionated Grafana observability stack.",
			URLTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := ".zip"}}

						{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
						{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
						{{ $arch = "amd64" }}
						{{- else if eq .Arch "armv6l" -}}
						{{ $arch = "armv6" }}
						{{- else if eq .Arch "armv7l" -}}
						{{ $arch = "armv7" }}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = ".exe.zip"}}
						{{- end -}}
						https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/grafana-agent-{{$os}}-{{$arch}}{{$ext}}
						`,
			BinaryTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := ""}}

						{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
						{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
						{{ $arch = "amd64" }}
						{{- else if eq .Arch "armv6l" -}}
						{{ $arch = "armv6" }}
						{{- else if eq .Arch "armv7l" -}}
						{{ $arch = "armv7" }}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{- end -}}
						grafana-agent-{{$os}}-{{$arch}}{{$ext}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:       "scaleway",
			Repo:        "scaleway-cli",
			Name:        "scaleway-cli",
			Description: "Scaleway CLI is a tool to help you pilot your Scaleway infrastructure directly from your terminal.",
			BinaryTemplate: `
							{{$os := .OS}}
							{{$arch := .Arch}}
							{{$ext := ""}}

							{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
							{{$arch = "arm64"}}
							{{- else if eq .Arch "x86_64" -}}
							{{ $arch = "amd64" }}
							{{- end -}}

							{{ if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{$ext = ".exe"}}
							{{- end -}}
							{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}{{$ext}}
							`,
		})

	tools = append(tools,
		Tool{
			Owner:       "anchore",
			Repo:        "syft",
			Name:        "syft",
			Description: "CLI tool and library for generating a Software Bill of Materials from container images and filesystems",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := "tar.gz"}}

				{{$arch := .Arch}}
				{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$ext = "zip"}}
				{{- end -}}

				{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "anchore",
			Repo:        "grype",
			Name:        "grype",
			Description: "A vulnerability scanner for container images and filesystems",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := "tar.gz"}}

				{{$arch := .Arch}}
				{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$ext = "zip"}}
				{{- end -}}

				{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
				`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "cluster-api-provider-aws",
			Name:        "clusterawsadm",
			Description: "Kubernetes Cluster API Provider AWS Management Utility",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := ""}}

				{{- if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$ext = ".exe"}}
				{{- end -}}

				clusterawsadm-{{$os}}-{{$arch}}{{$ext}}
				`,
		})
	tools = append(tools,
		Tool{
			Owner:       "schollz",
			Repo:        "croc",
			Name:        "croc",
			Description: "Easily and securely send things from one computer to another",
			BinaryTemplate: `
					{{$os := .OS}}
					{{$arch := .Arch}}
					{{$ext := "tar.gz"}}

					{{- if eq .OS "darwin" -}}
					{{$os = "macOS"}}
					{{- else if eq .OS "linux" -}}
					{{ $os = "Linux" }}
					{{- end -}}

					{{- if eq .Arch "aarch64" -}}
					{{$arch = "ARM64"}}
					{{- else if eq .Arch "arm64" -}}
					{{ $arch = "ARM64" }}
					{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "64bit" }}
					{{- else if eq .Arch "armv7l" -}}
					{{ $arch = "ARM" }}
					{{- end -}}

					{{ if HasPrefix .OS "ming" -}}
					{{$os = "Windows"}}
					{{$ext = "zip"}}
					{{- end -}}


					croc_v{{.VersionNumber}}_{{$os}}-{{$arch}}.{{$ext}}
					`,
		})

	// tools = append(tools,
	// 	Tool{
	// 		Owner:       "cloudnative-pg",
	// 		Repo:        "cloudnative-pg",
	// 		Name:        "kubectl-cnpg",
	// 		Description: "This plugin provides multiple commands to help you manage your CloudNativePG clusters.",
	// 		BinaryTemplate: `
	// 				{{ $os := .OS }}
	// 				{{ $arch := .Arch }}

	// 				{{- if eq .Arch "aarch64" -}}
	// 				{{ $arch = "arm64" }}
	// 				{{- else if eq .Arch "arm64" -}}
	// 				{{ $arch = "arm64" }}
	// 				{{- else if eq .Arch "armv7l" -}}
	// 				{{ $arch = "armv7" }}
	// 				{{- end -}}

	// 				{{ if HasPrefix .OS "ming" -}}
	// 				{{$os = "windows"}}
	// 				{{- end -}}

	// 				kubectl-cnpg_{{ .VersionNumber }}_{{ $os }}_{{ $arch }}.tar.gz
	// 				`,
	// 	})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "fstail",
			Name:        "fstail",
			Description: "Tail modified files in a directory.",
			BinaryTemplate: `
				{{$arch := ""}}
				{{$os := ""}}
				{{$ext := ""}}

				{{- if eq .Arch "aarch64" -}}
				{{$arch = "-arm64"}}
				{{- else if eq .Arch "arm64" -}}
				{{$arch = "-arm64"}}
				{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
				{{$arch = "-armhf"}}
				{{- end -}}

				{{ if eq .OS "darwin" -}}
				{{$os = "-darwin"}}
				{{ else if HasPrefix .OS "ming" -}}
				{{$ext = ".exe"}}
				{{- end -}}

				{{.Name}}{{$os}}{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "alexellis",
			Repo:        "ssync",
			Name:        "ssync",
			Description: "Sync files from one machine to another.",
			BinaryTemplate: `
				{{$arch := ""}}
				{{$os := ""}}
				{{$ext := ""}}

				{{- if eq .Arch "aarch64" -}}
				{{$arch = "-arm64"}}
				{{- else if eq .Arch "arm64" -}}
				{{$arch = "-arm64"}}
				{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
				{{$arch = "-armhf"}}
				{{- end -}}

				{{ if eq .OS "darwin" -}}
				{{$os = "-darwin"}}
				{{ else if HasPrefix .OS "ming" -}}
				{{$ext = ".exe"}}
				{{- end -}}

				{{.Name}}{{$os}}{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "self-actuated",
			Repo:        "actions-usage",
			Name:        "actions-usage",
			Description: "Get usage insights from GitHub Actions.",
			BinaryTemplate: `
				{{$arch := ""}}
				{{$os := ""}}
				{{$ext := ""}}

				{{- if eq .Arch "aarch64" -}}
				{{$arch = "-arm64"}}
				{{- else if eq .Arch "arm64" -}}
				{{$arch = "-arm64"}}
				{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
				{{$arch = "-armhf"}}
				{{- end -}}

				{{ if eq .OS "darwin" -}}
				{{$os = "-darwin"}}
				{{ else if HasPrefix .OS "ming" -}}
				{{$ext = ".exe"}}
				{{- end -}}
				{{.Name}}{{$os}}{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "self-actuated",
			Repo:        "actuated-cli",
			Name:        "actuated-cli",
			Description: "Official CLI for actuated.dev",
			BinaryTemplate: `
					{{$arch := ""}}
					{{$os := ""}}
					{{$ext := ""}}

					{{- if eq .Arch "aarch64" -}}
					{{$arch = "-arm64"}}
					{{- else if eq .Arch "arm64" -}}
					{{$arch = "-arm64"}}
					{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
					{{$arch = "-armhf"}}
					{{- end -}}

					{{ if eq .OS "darwin" -}}
					{{$os = "-darwin"}}
					{{ else if HasPrefix .OS "ming" -}}
					{{$ext = ".exe"}}
					{{- end -}}
					{{.Name}}{{$os}}{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cert-manager",
			Repo:        "cmctl",
			Name:        "cmctl",
			Description: "cmctl is a CLI tool that helps you manage cert-manager and its resources inside your cluster.",
			BinaryTemplate: `
						{{$os := .OS}}
						{{$arch := "arm"}}
						{{$ext := ""}}
						{{- if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
						{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
						{{$arch = "amd64"}}
						{{- end -}}
						{{ if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = ".exe"}}
						{{- end -}}
						cmctl_{{$os}}_{{$arch}}{{$ext}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:       "yt-dlp",
			Repo:        "yt-dlp",
			Name:        "yt-dlp",
			Description: "Fork of youtube-dl with additional features and fixes",
			BinaryTemplate: `
						{{$arch := ""}}
						{{$os := ""}}
						{{$ext := ""}}

						{{- if eq .OS "linux" -}}
							{{$os = "linux"}}
						{{- else if eq .OS "darwin" -}}
							{{$os = "macos"}}
						{{- end }}

						{{- if eq .Arch "aarch64" -}}
						{{$arch = "_aarch64"}}
						{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
						{{$arch = "_armv7l"}}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
						{{$ext = ".exe"}}
						{{$arch = "x86"}}
						{{- end -}}
						{{.Name}}_{{$os}}{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "seaweedfs",
			Repo:        "seaweedfs",
			Name:        "seaweedfs",
			Description: "SeaweedFS is a fast distributed storage system for blobs, objects, files, and data lake, for billions of files!",
			URLTemplate: `
							{{$arch := ""}}
							{{$os := .OS}}
							{{$ext := ".tar.gz"}}

							{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$arch = "arm64"}}
							{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
							{{$arch = "arm"}}
							{{- else if eq .Arch "x86_64" -}}
							{{$arch = "amd64"}}
							{{- end -}}

							https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$os}}_{{$arch}}{{$ext}}
							`,
			BinaryTemplate: `weed`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kyverno",
			Repo:        "kyverno",
			Name:        "kyverno",
			Description: "CLI to apply and test Kyverno policies outside a cluster.",
			URLTemplate: `
				{{$arch := .Arch}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "x86_64"}}
				{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
				{{$arch = "arm64"}}
				{{- end -}}

				{{$os := .OS}}
				{{$extStr := "tar.gz"}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{$extStr = "zip"}}
				{{- end -}}
				https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-cli_{{.Version}}_{{$os}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "replicatedhq",
			Repo:        "replicated",
			Name:        "replicated",
			Description: "CLI for interacting with the Replicated Vendor API",
			URLTemplate: `
				{{$arch := ""}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "amd64"}}
				{{- end -}}

				{{$osStr := ""}}
				{{- if eq .OS "darwin" -}}
				{{$osStr = "darwin"}}
				{{$arch = "all"}}
				{{- else if eq .OS "linux" -}}
				{{$osStr = "linux"}}
				{{- end -}}

				{{$extStr := "tar.gz"}}

				https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "vladimirvivien",
			Repo:        "ktop",
			Name:        "ktop",
			Description: "A top-like tool for your Kubernetes cluster.",
			URLTemplate: `
					{{$arch := .Arch}}
					{{ if eq .Arch "x86_64" -}}
					{{$arch = "amd64"}}
					{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
					{{$arch = "arm64"}}
					{{- else if eq .Arch "armv7l" -}}
					{{$arch = "armv7"}}
					{{- end -}}

					{{$os := .OS}}
					{{$ext := "tar.gz"}}

					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.Version}}_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner: "kube-burner",
			Repo:  "kube-burner",
			Name:  "kube-burner",
			// Pinned to v2.8.1, transient: v2.8.2 (latest) ships no binaries.
			// Upstream issue kube-burner/kube-burner#1296
			// https://github.com/kube-burner/kube-burner/issues/1296
			// Unpin once binaries are restored.
			Version:     "v2.8.1",
			Description: "A tool aimed at stressing Kubernetes clusters by creating or deleting a high quantity of objects.",
			BinaryTemplate: `
 					{{$os := .OS}}
 					{{$arch := .Arch}}
 					{{$ext := "tar.gz"}}

 					{{- if eq .OS "darwin" -}}
 						{{$os = "darwin"}}
 					{{- else if eq .OS "linux" -}}
 						{{ $os = "linux" }}
					{{- else if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = "zip"}}
 					{{- end -}}

					{{- if eq .Arch "aarch64" -}}
						{{$arch = "arm64"}}
					{{- else if eq .Arch "arm64" -}}
						{{ $arch = "arm64" }}
					{{- else if eq .Arch "x86_64" -}}
						{{$arch = "x86_64"}}
					{{- end -}}

					{{.Name}}-V{{.VersionNumber}}-{{$os}}-{{$arch}}.{{$ext}}
 					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "openshift",
			Repo:        "installer",
			Name:        "openshift-install",
			Description: "CLI to install an OpenShift 4.x cluster.",
			URLTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := "tar.gz"}}
						{{$version := .VersionNumber}}

						{{- if eq .OS "darwin" -}}
							{{$os = "mac"}}
						{{- end -}}

						{{- if eq .Arch "aarch64" -}}
							{{$arch = "-arm64"}}
						{{- else if eq .Arch "arm64" -}}
							{{ $arch = "-arm64" }}
						{{- else if eq .Arch "x86_64" -}}
							{{ $arch = "" }}
						{{- end -}}

						{{- if eq .VersionNumber "" -}}
							{{$version = "4.13.0"}}
						{{- end -}}

						https://mirror.openshift.com/pub/openshift-v4/clients/ocp/{{$version}}/{{.Name}}-{{$os}}{{$arch}}.tar.gz
						`,
		})

	tools = append(tools,
		Tool{
			Owner:       "openshift",
			Repo:        "oc",
			Name:        "oc",
			Description: "Client to use an OpenShift 4.x cluster.",
			URLTemplate: `
						{{$os := .OS}}
						{{$arch := .Arch}}
						{{$ext := "tar.gz"}}
						{{$version := .VersionNumber}}

						{{- if eq .OS "darwin" -}}
							{{$os = "mac"}}
						{{- else if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{$ext = "zip"}}
						{{- end -}}

						{{- if eq .Arch "aarch64" -}}
							{{$arch = "-arm64"}}
						{{- else if eq .Arch "arm64" -}}
							{{ $arch = "-arm64" }}
						{{- else if eq .Arch "x86_64" -}}
							{{ $arch = "" }}
						{{- end -}}

						{{- if eq .VersionNumber "" -}}
							{{$version = "latest"}}
						{{- end -}}

						https://mirror.openshift.com/pub/openshift-v4/clients/ocp/{{$version}}/openshift-client-{{$os}}{{$arch}}.{{$ext}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:          "crc-org",
			Repo:           "crc",
			Name:           "crc",
			Description:    "CRC is a tool to help you run containers. It manages local VMs to run an OpenShift 4.x cluster.",
			BinaryTemplate: `crc`,
			URLTemplate: `
						{{$arch := .Arch}}
						{{$version := .VersionNumber}}
						{{$os := .OS}}

						{{- if eq .Arch "aarch64" -}}
							{{$arch = "arm64"}}
						{{- else if eq .Arch "arm64" -}}
							{{$arch = "arm64"}}
						{{- else if eq .Arch "x86_64" -}}
							{{$arch = "amd64"}}
						{{- end -}}

						{{- if eq .VersionNumber "" -}}
							{{$version = "latest"}}
						{{- end -}}

						{{- if eq $os "linux" -}}
							https://mirror.openshift.com/pub/openshift-v4/clients/crc/{{$version}}/crc-linux-{{$arch}}.tar.xz
						{{- else -}}
							https://mirror.openshift.com/pub/openshift-v4/clients/crc/{{$version}}/crc-{{$os}}-{{$arch}}.tar.xz
						{{- end -}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:       "atuinsh",
			Repo:        "atuin",
			Name:        "atuin",
			Description: "Sync, search, and backup shell history with Atuin.",
			URLTemplate: `
					{{$os := .OS}}
					{{$arch := .Arch}}
					{{$ext := "tar.gz"}}

					{{- if eq .OS "darwin" -}}
						{{$os = "apple-darwin"}}
					{{- else if eq .OS "linux" -}}
						{{$os = "unknown-linux-gnu"}}
					{{- end -}}

					{{- if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
						{{$arch = "x86_64"}}
					{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
						{{$arch = "aarch64"}}
					{{- end -}}

					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}-{{$arch}}-{{$os}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "project-copacetic",
			Repo:        "copacetic",
			Name:        "copa",
			Description: "CLI for patching container images",
			URLTemplate: `
				{{$arch := ""}}
				{{ if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
				{{$arch = "amd64"}}
				{{- end -}}

				{{$osStr := ""}}
				{{- if eq .OS "linux" -}}
				{{$osStr = "linux"}}
				{{- end -}}

				{{$extStr := "tar.gz"}}

				https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "go-task",
			Repo:        "task",
			Name:        "task",
			Description: "A simple task runner and build tool",
			BinaryTemplate: `
					{{$os := .OS}}
					{{$arch := .Arch}}
					{{$ext := "tar.gz"}}

					{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
						{{$arch = "arm64"}}
					{{- else if eq .Arch "x86_64" -}}
						{{ $arch = "amd64" }}
					{{- else if eq .Arch "armv7l" -}}
						{{ $arch = "arm" }}
					{{- end -}}

					{{ if HasPrefix .OS "ming" -}}
					{{$os = "windows"}}
					{{$ext = "zip"}}
					{{- end -}}

					{{.Name}}_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "1password",
			Name:        "op",
			Description: "1Password CLI enables you to automate administrative tasks and securely provision secrets across development environments.",
			URLTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$version := .Version}}

				{{- if eq .Version "" -}}
					{{ $version = "v2.17.0" }}
				{{- end -}}

				{{- if eq .Arch "aarch64" -}}
					{{ $arch = "arm64" }}
				{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "amd64" }}
				{{- else if eq .Arch "armv7l" -}}
					{{ $arch = "arm" }}
				{{- end -}}

				{{ if HasPrefix .OS "ming" -}}
				{{$os = "windows"}}
				{{- end -}}

				https://cache.agilebits.com/dist/1P/op2/pkg/{{$version}}/op_{{$os}}_{{$arch}}_{{$version}}.zip`,
		})

	tools = append(tools,
		Tool{
			Owner:       "charmbracelet",
			Repo:        "vhs",
			Name:        "vhs",
			Description: "CLI for recording demos",
			URLTemplate: `
					{{$arch := .Arch}}
					{{ if (eq .Arch "x86_64") -}}
					{{$arch = "x86_64"}}
					{{- else if eq .Arch "aarch64" -}}
					{{$arch = "arm64"}}
					{{- end -}}

					{{$osStr := ""}}
					{{$extStr := "tar.gz"}}
					{{- if eq .OS "darwin" -}}
					{{$osStr = "Darwin"}}
					{{- else if eq .OS "linux" -}}
					{{$osStr = "Linux"}}
					{{- else if HasPrefix .OS "ming" -}}
					{{$osStr = "Windows"}}
					{{$extStr = "zip"}}
					{{- end -}}

					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "skupperproject",
			Repo:        "skupper",
			Name:        "skupper",
			Description: "Skupper is an implementation of a Virtual Application Network, enabling rich hybrid cloud communication",
			BinaryTemplate: `
					{{$os := .OS}}
					{{$arch := .Arch}}
					{{$ext := "tgz"}}

					{{- if eq .OS "darwin" -}}
					{{$os = "mac"}}
					{{- else if eq .OS "linux" -}}
					{{ $os = "linux" }}
					{{- end -}}

					{{- if eq .Arch "aarch64" -}}
					{{$arch = "arm64"}}
					{{- else if eq .Arch "arm64" -}}
					{{ $arch = "arm64" }}
					{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "amd64" }}
					{{- else if eq .Arch "armv7l" -}}
					{{ $arch = "arm32" }}
					{{- end -}}

					{{ if HasPrefix .OS "ming" -}}
					{{$os = "windows"}}
					{{$ext = "zip"}}
					{{- end -}}


					skupper-cli-{{.VersionNumber}}-{{$os}}-{{$arch}}.{{$ext}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "kwok",
			Name:        "kwok",
			Description: "KWOK stands for Kubernetes WithOut Kubelet, responsible for simulating the lifecycle of fake nodes, pods, and other Kubernetes API resources",
			BinaryTemplate: `
			{{ $os := .OS }}
			{{ $arch := .Arch }}
			{{ $ext := "" }}

			{{- if HasPrefix .OS "ming" -}}
				{{ $os = "windows" }}
				{{ $ext = ".exe" }}
			{{- end -}}

			{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
				{{ $arch = "arm64" }}
			{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
			{{- end -}}

			kwok-{{$os}}-{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubernetes-sigs",
			Repo:        "kwok",
			Name:        "kwokctl",
			Description: "CLI tool designed to streamline the creation and management of clusters, with nodes simulated by `kwok`",
			BinaryTemplate: `
			{{ $os := .OS }}
			{{ $arch := .Arch }}

			{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
				{{ $arch = "arm64" }}
			{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
			{{- end -}}

			kwokctl-{{$os}}-{{$arch}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "rgee0",
			Repo:        "snowmachine",
			Name:        "snowmachine",
			Description: "Festive cheer for your terminal.",
			BinaryTemplate: `{{ if HasPrefix .OS "ming" -}}
	{{.Name}}.exe
	{{- else if eq .OS "darwin" -}}
	  {{- if eq .Arch "arm64" -}}
	{{.Name}}-darwin-arm64
	  {{- else -}}
	{{.Name}}-darwin
	  {{- end -}}
	{{- else if eq .Arch "armv6l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "armv7l" -}}
	{{.Name}}-armhf
	{{- else if eq .Arch "aarch64" -}}
	{{.Name}}-arm64
	{{- else -}}
	{{.Name}}
	{{- end -}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cloud-hypervisor",
			Repo:        "cloud-hypervisor",
			Name:        "cloud-hypervisor",
			Description: "Cloud Hypervisor is an open source Virtual Machine Monitor (VMM) that runs on top of the KVM hypervisor and the Microsoft Hypervisor (MSHV).",
			BinaryTemplate: `
				{{ $os := .OS }}
				{{ $arch := .Arch }}
				{{ $ext := "" }}

				{{- if (eq .Arch "aarch64") -}}
					{{ $ext = "-aarch64" }}
				{{- end -}}

				cloud-hypervisor-static{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "cloud-hypervisor",
			Repo:        "cloud-hypervisor",
			Name:        "ch-remote",
			Description: "The ch-remote binary is used for controlling an running Virtual Machine.",
			BinaryTemplate: `
					{{ $os := .OS }}
					{{ $arch := .Arch }}
					{{ $ext := "" }}

					{{- if (eq .Arch "aarch64") -}}
						{{ $ext = "-aarch64" }}
					{{- end -}}

					ch-remote-static{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "gptscript-ai",
			Repo:        "gptscript",
			Name:        "gptscript",
			Description: "Natural Language Programming",
			BinaryTemplate: `
					{{ $os := .OS }}
					{{ $arch := .Arch }}
					{{ $ext := "tar.gz" }}

					{{- if eq .Arch "aarch64" -}}
					{{$arch = "arm64"}}
					{{- else if eq .Arch "arm64" -}}
					{{ $arch = "arm64" }}
					{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "amd64" }}
					{{- end -}}

					{{ if HasPrefix .OS "ming" -}}
					{{$os = "windows"}}
					{{$ext = "zip"}}
					{{- end -}}

					{{- if eq .OS "darwin" -}}
					{{$os = "macOS"}}
					{{ $arch = "universal" }}
					{{- else if eq .OS "linux" -}}
					{{ $os = "linux" }}
					{{- end -}}


					gptscript-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "regclient",
			Repo:        "regclient",
			Name:        "regctl",
			Description: "Utility for accessing docker registries",
			BinaryTemplate: `
					{{ $os := .OS }}
					{{ $arch := .Arch }}
					{{ $ext := "" }}

					{{- if eq .Arch "aarch64" -}}
					{{$arch = "arm64"}}
					{{- else if eq .Arch "arm64" -}}
					{{ $arch = "arm64" }}
					{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "amd64" }}
					{{- end -}}

					{{ if HasPrefix .OS "ming" -}}
					{{$os = "windows"}}
					{{$ext = ".exe"}}
					{{- end -}}

					regctl-{{$os}}-{{$arch}}{{$ext}}
					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "zegl",
			Repo:        "kube-score",
			Name:        "kube-score",
			Description: "A tool that performs static code analysis of your Kubernetes object definitions.",
			BinaryTemplate: `
			{{$os := .OS}}
			{{$arch := .Arch}}
			{{$ext := "tar.gz"}}

			{{- if HasPrefix .OS "ming" -}}
			{{ $os = "windows" }}
			{{ $ext = "exe" }}
		{{- end -}}

			{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
				{{$arch = "arm64"}}
			{{- else if eq .Arch "x86_64" -}}
				{{ $arch = "amd64" }}
			{{- end -}}

			{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "kubecolor",
			Repo:        "kubecolor",
			Name:        "kubecolor",
			Description: "KubeColor is a kubectl replacement used to add colors to your kubectl output.",
			BinaryTemplate: `
				{{$os := .OS}}
				{{$arch := .Arch}}
				{{$ext := "tar.gz"}}

				{{- if HasPrefix .OS "ming" -}}
				{{ $os = "windows" }}
				{{ $ext = "exe" }}
			{{- end -}}

				{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
					{{$arch = "arm64"}}
				{{- else if eq .Arch "x86_64" -}}
					{{ $arch = "amd64" }}
				{{- end -}}

				{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "jesseduffield",
			Repo:        "lazydocker",
			Name:        "lazydocker",
			Description: "A simple terminal UI for both docker and docker-compose, written in Go with the gocui library.",
			BinaryTemplate: `
			{{$os := .OS}}
			{{$arch := .Arch}}
			{{$ext := "tar.gz"}}

			{{ if HasPrefix .OS "ming" -}}
			    {{$ext = "zip"}}
			{{- end -}}

			{{- if eq .Arch "aarch64" -}}
				{{$arch = "arm64"}}
			{{- else if eq .Arch "armv6l" -}}
				{{ $arch = "armv6" }}
			{{- else if eq .Arch "armv7l" -}}
				{{ $arch = "armv7" }}
			{{- end -}}

			{{$osStr := ""}}
			{{ if HasPrefix .OS "ming" -}}
				{{$osStr = "Windows"}}
			{{- else if eq .OS "linux" -}}
				{{$osStr = "Linux"}}
			{{- else if eq .OS "darwin" -}}
				{{$osStr = "Darwin"}}
			{{- end -}}

			{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "keploy",
			Repo:        "keploy",
			Name:        "keploy",
			Description: "Test generation for Developers. Generate tests and stubs for your application that actually work!",
			BinaryTemplate: `
						{{ $os := .OS }}
						{{ $arch := .Arch }}
						{{ $ext := "tar.gz" }}

						{{- if eq .Arch "aarch64" -}}
							{{$arch = "arm64"}}
						{{- else if eq .Arch "arm64" -}}
							{{ $arch = "arm64" }}
						{{- else if eq .Arch "x86_64" -}}
							{{ $arch = "amd64" }}
						{{- end -}}

						{{ if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{ $ext := "tar.gz" }}

						{{- end -}}

						{{- if eq .OS "darwin" -}}
							{{$os = "darwin"}}
							{{$arch = "all"}}
						{{- else if eq .OS "linux" -}}
							{{ $os = "linux" }}
						{{- end -}}

						keploy_{{$os}}_{{$arch}}.{{$ext}}
						`,
		})
	tools = append(tools,
		Tool{
			Owner:       "iximiuz",
			Repo:        "labctl",
			Name:        "labctl",
			Description: "iximiuz Labs control - start remote microVM playgrounds from the command line.",
			BinaryTemplate: `
							{{ $os := .OS }}
							{{ $arch := .Arch }}
							{{ $ext := "tar.gz" }}

							{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							    {{ $arch = "arm64" }}
							{{- else if eq .Arch "x86_64" -}}
								{{ $arch = "amd64" }}
							{{- end -}}

							{{- if eq .OS "darwin" -}}
								{{$os = "darwin"}}
							{{- else if eq .OS "linux" -}}
								{{ $os = "linux" }}
							{{- end -}}

							labctl_{{$os}}_{{$arch}}.{{$ext}}
							`,
		})

	tools = append(tools,
		Tool{
			Owner:           "gitlab-org",
			Repo:            "cli",
			Name:            "glab",
			Description:     "A GitLab CLI tool bringing GitLab to your command line.",
			VersionStrategy: GitLabVersionStrategy,
			URLTemplate: `
			{{ $osStr := .OS }}
            {{ $arch := .Arch }}
			{{ $extStr := "tar.gz" }}

            {{- if eq .Arch "x86_64" -}}
            {{$arch = "amd64"}}
            {{- else if eq .Arch "armv6l" -}}
            {{$arch = "armv6"}}
            {{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
			{{$arch = "arm64"}}
            {{- end -}}

            {{- if HasPrefix .OS "ming" -}}
            {{$osStr = "windows"}}
			{{$extStr = "zip"}}
            {{- end -}}

            https://gitlab.com/{{.Owner}}/{{.Repo}}/-/releases/{{.Version}}/downloads/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "Telemaco019",
			Repo:        "duplik8s",
			Name:        "duplik8s",
			Description: "kubectl plugin to duplicate resources in a Kubernetes cluster.",
			BinaryTemplate: `
							{{ $os := .OS }}
							{{ $arch := .Arch }}
							{{ $ext := "tar.gz" }}

							{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							    {{ $arch = "arm64" }}
							{{- end -}}

							{{ if HasPrefix .OS "ming" -}}
								{{$os = "Windows"}}
								{{ $ext = "zip" }}
							{{- end -}}

							{{- if eq .OS "darwin" -}}
								{{$os = "Darwin"}}
							{{- else if eq .OS "linux" -}}
								{{ $os = "Linux" }}
							{{- end -}}

							duplik8s_{{$os}}_{{$arch}}.{{$ext}}
							`,
		})
	tools = append(tools,
		Tool{
			Owner:           "crossplane",
			Repo:            "crossplane",
			Name:            "crossplane",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Simplify some development and administration aspects of Crossplane.",
			// Pinned to v2.3.0, transient: v2.4.0 (latest) ships no binaries.
			// https://github.com/crossplane/crossplane/releases/tag/v2.4.0
			// No upstream issue filed; binaries expected in a follow-up release.
			// Unpin once binaries are restored.
			Version: "v2.3.0",
			URLTemplate: `
					{{$arch := .Arch}}
					{{$ext := "" }}
					{{- if (or (eq .Arch "x86_64") (eq .Arch "amd64")) -}}
						{{$arch = "amd64"}}
					{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
						{{$arch = "arm64"}}
					{{- else if eq .Arch "armv7l" -}}
						{{ $arch = "arm" }}
					{{- end -}}

					{{$os := .OS}}
					{{ if HasPrefix .OS "ming" -}}
					{{$ext = ".exe" }}
					{{$os = "windows"}}
					{{- end -}}

					https://releases.crossplane.io/stable/{{.Version}}/bin/{{$os}}_{{$arch}}/crank{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "openshift",
			Repo:            "rosa",
			Name:            "rosa",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Red Hat OpenShift on AWS (ROSA) command line tool",
			// v1.2.65 changed asset naming from rosa_Linux_x86_64.tar.gz
			// to rosa_linux_amd64.zip. Naming change queried upstream in
			// openshift/rosa#3499.
			// https://github.com/openshift/rosa/issues/3499
			BinaryTemplate: `
							{{$os := .OS}}
							{{$arch := .Arch}}
							{{$ext := "zip"}}

							{{- if eq .OS "darwin" -}}
								{{$os = "darwin"}}
							{{- else if eq .OS "linux" -}}
								{{$os = "linux"}}
							{{- else if HasPrefix .OS "ming" -}}
								{{$os = "windows"}}
							{{- end -}}

							{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
								{{$arch = "arm64"}}
							{{- else if eq .Arch "x86_64" -}}
								{{$arch = "amd64"}}
							{{- end -}}

						rosa_{{$os}}_{{$arch}}.{{$ext}}
						`,
		})

	tools = append(tools,
		Tool{
			Owner:           "kubie-org",
			Repo:            "kubie",
			Name:            "kubie",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "A more powerful alternative to kubectx and kubens",
			BinaryTemplate: `
								{{$os := .OS}}
								{{$arch := .Arch}}

								{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
									{{$arch = "arm64"}}
								{{- else if eq .Arch "x86_64" -}}
                                    {{$arch = "amd64"}}
								{{- else if eq .Arch "armv7l" -}}
                                    {{$arch = "arm32"}}
								{{- end -}}

							kubie-{{$os}}-{{$arch}}
							`,
		})

	tools = append(tools,
		Tool{
			Owner:           "awslabs",
			Repo:            "eks-node-viewer",
			Name:            "eks-node-viewer",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "eks-node-viewer is a tool for visualizing dynamic node usage within an EKS cluster.",
			BinaryTemplate: `
									{{$os := .OS}}
									{{$arch := .Arch}}
									{{$ext := ""}}

									{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
										{{$arch = "arm64"}}
									{{- end -}}

									{{- if eq .OS "darwin" -}}
										{{$os = "Darwin"}}
										{{$arch = "all"}}
									{{- else if eq .OS "linux" -}}
										{{$os = "Linux"}}
									{{- else if HasPrefix .OS "ming" -}}
										{{$os = "Windows"}}
										{{$ext = ".exe"}}
									{{- end -}}

								eks-node-viewer_{{$os}}_{{$arch}}{{$ext}}
								`,
		})

	tools = append(tools,
		Tool{
			Owner:           "rclone",
			Repo:            "rclone",
			Name:            "rclone",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "'rsync for cloud storage' - Google Drive, S3, Dropbox, Backblaze B2, One Drive, Swift, Hubic, Wasabi, Google Cloud Storage, Azure Blob, Azure Files, Yandex Files",
			BinaryTemplate: `
								{{$os := .OS}}
								{{$arch := .Arch}}
								{{$ext := "zip"}}

								{{- if eq .OS "darwin" -}}
									{{$os = "osx"}}
								{{- else if eq .OS "linux" -}}
									{{$os = "linux"}}
								{{- else if HasPrefix .OS "ming" -}}
									{{$os = "windows"}}
								{{- end -}}

								{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
									{{$arch = "arm64"}}
								{{- else if eq .Arch "x86_64" -}}
                                    {{$arch = "amd64"}}
								{{- else if eq .Arch "armv7l" -}}
                                    {{$arch = "arm-v7"}}
								{{- end -}}

							rclone-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}
							`,
		})

	tools = append(tools,
		Tool{
			Owner:           "restic",
			Repo:            "restic",
			Name:            "restic",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Restic is a backup program that encrypts data by default and supports multiple backends.",
			BinaryTemplate: `{{$os := .OS}}
								{{$arch := .Arch}}

								{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
									{{$arch = "arm64"}}
								{{- else if eq .Arch "x86_64" -}}
									{{$arch = "amd64"}}
								{{- else if eq .Arch "armv7l" -}}
									{{$arch = "arm"}}
								{{- end -}}

								{{- if HasPrefix .OS "ming" -}}
									{{.Name}}_{{.VersionNumber}}_windows_{{$arch}}
								{{- else -}}
									{{.Name}}
								{{- end -}}
								`,
			URLTemplate: `
								{{$os := .OS}}
								{{$arch := .Arch}}
								{{$ext := "bz2"}}

								{{- if eq .OS "darwin" -}}
									{{$os = "darwin"}}
								{{- else if eq .OS "linux" -}}
									{{$os = "linux"}}
								{{- else if HasPrefix .OS "ming" -}}
									{{$os = "windows"}}
									{{$ext = "zip"}}
								{{- end -}}

								{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
									{{$arch = "arm64"}}
								{{- else if eq .Arch "x86_64" -}}
									{{$arch = "amd64"}}
								{{- else if eq .Arch "armv7l" -}}
									{{$arch = "arm"}}
								{{- end -}}

								https://github.com/restic/restic/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
								`,
		})

	tools = append(tools,
		Tool{
			Owner:           "grafana",
			Repo:            "alloy",
			Name:            "alloy",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "OpenTelemetry Collector distribution with programmable pipelines",
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "linux" -}}
	{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
	    {{$fileName = "alloy-linux-arm64.zip"}}
	{{ else if eq .Arch "x86_64" -}}
        {{$fileName = "alloy-linux-amd64.zip"}}
    {{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
	{{$fileName = "alloy-darwin-arm64.zip"}}
	{{ else if eq .Arch "x86_64" -}}
	{{$fileName = "alloy-darwin-amd64.zip"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
    {{$fileName = "alloy-windows-amd64.exe.zip"}}
{{- end -}}

https://github.com/grafana/alloy/releases/download/{{.Version}}/{{$fileName}}`,

			BinaryTemplate: `
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{.Name}}-linux-amd64
	{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
		{{.Name}}-linux-arm64
		{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{.Name}}-darwin-amd64
	{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
		{{.Name}}-darwin-arm64
		{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	                                  {{.Name}}-windows-amd64
									{{- end -}}
								`,
		})

	tools = append(tools,
		Tool{
			Owner:           "dotenv-linter",
			Repo:            "dotenv-linter",
			Name:            "dotenv-linter",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "A lightning-fast linter for .env files.",
			BinaryTemplate: `
								{{$os := .OS}}
								{{$arch := .Arch}}
								{{$ext := "tar.gz"}}

								{{- if HasPrefix .OS "ming" -}}
									{{$os = "win"}}
									{{- if eq .Arch "x86_64" -}}
										{{$arch = "x64"}}
									{{- end -}}
									{{$ext = "zip"}}
								{{- end -}}

							{{.Name}}-{{$os}}-{{$arch}}.{{$ext}}
							`,
		})
	tools = append(tools,
		Tool{
			Owner:           "sinclairtarget",
			Repo:            "git-who",
			Name:            "git-who",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Git blame for file trees.",
			BinaryTemplate: `
									{{$os := .OS}}
									{{$arch := .Arch}}
									{{$ext := "tar.gz"}}

									{{- if eq .Arch "x86_64" -}}
											{{$arch = "amd64"}}
									{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
											{{$arch = "arm64"}}
									{{- else if eq .Arch "armv7l" -}}
                                            {{$arch = "arm"}}
									{{- end -}}

								gitwho_{{.Version}}_{{$os}}_{{$arch}}.{{$ext}}
								`,
		})
	tools = append(tools,
		Tool{
			Owner:           "pulumi",
			Repo:            "pulumi",
			Name:            "pulumi",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "Infrastructure as Code in any programming language.",
			BinaryTemplate: `
								{{$os := .OS}}
								{{$arch := .Arch}}
								{{$ext := "tar.gz"}}

								{{- if eq .Arch "x86_64" -}}
									{{$arch = "x64"}}
								{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
									{{$arch = "arm64"}}
								{{- end -}}

								{{- if HasPrefix .OS "ming" -}}
									{{$os = "windows"}}
									{{$ext = "zip"}}
								{{- end -}}

								{{.Name}}-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}
									`,
		})

	tools = append(tools,
		Tool{
			Owner:          "BurntSushi",
			Repo:           "ripgrep",
			Name:           "rg",
			Description:    "ripgrep recursively searches directories for a regex pattern while respecting your gitignore",
			BinaryTemplate: `rg`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-unknown-linux-musl"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "aarch64-unknown-linux-gnu"}}
	{{ else if eq .Arch "armv7l" -}}
		{{$target = "armv7-unknown-linux-musleabihf"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-apple-darwin"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "aarch64-apple-darwin"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{$ext = "zip"}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-pc-windows-msvc"}}
	{{- end -}}
{{- end -}}
https://github.com/BurntSushi/ripgrep/releases/download/{{.Version}}/ripgrep-{{.Version}}-{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "nushell",
			Repo:           "nushell",
			Name:           "nu",
			Description:    "A new type of shell that can handle structured data like YAML really well",
			BinaryTemplate: `nu`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-unknown-linux-musl"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "aarch64-unknown-linux-gnu"}}
	{{ else if eq .Arch "armv7l" -}}
		{{$target = "armv7-unknown-linux-musleabihf"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-apple-darwin"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "aarch64-apple-darwin"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{$ext = "zip"}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-pc-windows-msvc"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/nu-{{.Version}}-{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "direnv",
			Repo:           "direnv",
			Name:           "direnv",
			Description:    "A tool to manage environment variables and unclutter your .profile",
			BinaryTemplate: `direnv`,
			URLTemplate: `
{{$target := ""}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "linux-amd64"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "linux-arm64"}}
	{{ else if eq .Arch "armv7l" -}}
		{{$target = "arm"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "darwin-amd64"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "darwin-arm64"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "windows-amd64"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/direnv.{{$target}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "openpubkey",
			Repo:           "opkssh",
			Name:           "opkssh",
			Description:    "A new type of shell that can handle structured data like YAML really well",
			BinaryTemplate: `opkssh`,
			URLTemplate: `
{{$target := ""}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "linux-amd64"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "linux-arm64"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "osx-amd64"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "osx-arm64"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "windows-amd64.exe"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/opkssh-{{$target}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "Azure",
			Repo:           "kubelogin",
			Name:           "kubelogin",
			Description:    "A Kubernetes credential (exec) plugin implementing azure authentication",
			BinaryTemplate: `kubelogin`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "zip"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "linux-amd64"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "linux-arm64"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "darwin-amd64"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "darwin-arm64"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "win-amd64"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/kubelogin-{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "starship",
			Repo:           "starship",
			Name:           "starship",
			Description:    "The minimal, blazing-fast, and infinitely customizable prompt for any shell!",
			BinaryTemplate: `starship`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-unknown-linux-musl"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "aarch64-unknown-linux-musl"}}
	{{ else if eq .Arch "armv7l" -}}
		{{$target = "armv7-unknown-linux-musleabihf"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-apple-darwin"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "aarch64-apple-darwin"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{$ext = "zip"}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-pc-windows-msvc"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/starship-{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "smallstep",
			Repo:           "cli",
			Name:           "step",
			Description:    "CLI for creating and managing cryptographic credentials with Smallstep.",
			VerifyStrategy: HashicorpShasumStrategy,
			VerifyTemplate: `
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/checksums.txt`,
			BinaryTemplate: `{{.Name}}`,
			URLTemplate: `
{{$target := ""}}
{{$version := .VersionNumber}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = printf "step_linux_%s_amd64.tar.gz" $version}}
	{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64") ) -}}
		{{$target = printf "step_linux_%s_arm64.tar.gz" $version}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = printf "step_darwin_%s_amd64.tar.gz" $version}}
	{{- else if (or (eq .Arch "arm64") (eq .Arch "aarch64") ) -}}
		{{$target = printf "step_darwin_%s_arm64.tar.gz" $version}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = printf "step_windows_%s_amd64.zip" $version}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$target}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "homeport",
			Repo:           "dyff",
			Name:           "dyff",
			Description:    "diff tool for YAML files, and sometimes JSON",
			BinaryTemplate: `dyff`,
			URLTemplate: `
{{$target := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "linux_amd64"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "linux_arm64"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "darwin_amd64"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "darwin_arm64"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "windows_amd64"}}
	{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/dyff_{{.VersionNumber}}_{{$target}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:           "grafana",
			Repo:            "loki",
			Name:            "logcli",
			VersionStrategy: GitHubVersionStrategy,
			Description:     "LogCLI is the command-line interface to Grafana Loki. It facilitates running LogQL queries against a Loki instance.",
			BinaryTemplate: `
									{{$os := .OS}}
									{{$arch := .Arch}}
									{{$target := ""}}

									{{- if eq .Arch "x86_64" -}}
										{{$arch = "amd64"}}
									{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
										{{$arch = "arm64"}}
									{{- end -}}

									{{- if HasPrefix .OS "ming" -}}
										{{$os = "windows"}}
									{{- end -}}

				{{.Name}}-{{$os}}-{{$arch}}`,
			URLTemplate: `
									{{$os := .OS}}
									{{$arch := .Arch}}
									{{$ext := "zip"}}
									{{$target := ""}}

									{{- if eq .Arch "x86_64" -}}
										{{$arch = "amd64"}}
									{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
										{{$arch = "arm64"}}
									{{- end -}}

									{{- if HasPrefix .OS "ming" -}}
										{{$os = "windows"}}
										{{$ext = "exe.zip"}}
									{{- end -}}

									https://github.com/grafana/loki/releases/download/{{.Version}}/{{.Name}}-{{$os}}-{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "FiloSottile",
			Repo:        "age",
			Name:        "age",
			Description: "A simple, modern, and secure file encryption tool.",
			BinaryTemplate: `
							{{$os := ""}}
							{{$ext := "tar.gz"}}
							{{ if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{$ext = "zip"}}
							{{- else if eq .OS "linux" -}}
							{{$os = "linux"}}
							{{- else if eq .OS "darwin" -}}
							{{$os = "darwin"}}
							{{- end -}}
							{{$arch := .Arch}}
							{{- if eq .Arch "x86_64" -}}
							{{$arch = "amd64"}}
							{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$arch = "arm64"}}
							{{- end -}}
							{{.Name}}-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "FiloSottile",
			Repo:        "age",
			Name:        "age-keygen",
			Description: "Key generation tool for age encryption.",
			BinaryTemplate: `
							{{$os := ""}}
							{{$ext := "tar.gz"}}
							{{ if HasPrefix .OS "ming" -}}
							{{$os = "windows"}}
							{{$ext = "zip"}}
							{{- else if eq .OS "linux" -}}
							{{$os = "linux"}}
							{{- else if eq .OS "darwin" -}}
							{{$os = "darwin"}}
							{{- end -}}
							{{$arch := .Arch}}
							{{- if eq .Arch "x86_64" -}}
							{{$arch = "amd64"}}
							{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$arch = "arm64"}}
							{{- end -}}
							age-{{.Version}}-{{$os}}-{{$arch}}.{{$ext}}`,
		})

	// Codex CLI
	tools = append(tools,
		Tool{
			Owner:           "openai",
			Repo:            "codex",
			Name:            "codex",
			Description:     "Codex CLI from OpenAI.",
			BinaryTemplate:  `codex`,
			PackageBinaries: []string{"codex", "codex-code-mode-host"},
			URLTemplate: `{{$arch := .Arch}}
{{- if eq .Arch "amd64" -}}
{{$arch = "x86_64"}}
{{- else if eq .Arch "arm64" -}}
{{$arch = "aarch64"}}
{{- end}}
{{$os := .OS}}
{{$ext := ".tar.gz"}}
{{- if HasPrefix .OS "ming" -}}
{{$os = "pc-windows-msvc"}}
{{- else if eq .OS "darwin" -}}
{{$os = "apple-darwin"}}
{{- else if eq .OS "linux" -}}
{{$os = "unknown-linux-musl"}}
{{- end}}
https://github.com/openai/codex/releases/download/{{.Version}}/codex-package-{{$arch}}-{{$os}}{{$ext}}`,
		})

	// Codex Code Mode Host
	tools = append(tools,
		Tool{
			Owner:       "openai",
			Repo:        "codex",
			Name:        "codex-code-mode-host",
			Description: "Codex code mode host from OpenAI.",
			BinaryTemplate: `{{$arch := .Arch}}
{{- if eq .Arch "amd64" -}}
{{$arch = "x86_64"}}
{{- else if eq .Arch "arm64" -}}
{{$arch = "aarch64"}}
{{- end}}
{{$os := .OS}}
{{- if HasPrefix .OS "ming" -}}
{{$os = "pc-windows-msvc"}}
{{- else if eq .OS "darwin" -}}
{{$os = "apple-darwin"}}
{{- else -}}
{{$os = "unknown-linux-musl"}}
{{- end}}
codex-code-mode-host-{{$arch}}-{{$os}}`,
			URLTemplate: `{{$arch := .Arch}}
{{- if eq .Arch "amd64" -}}
{{$arch = "x86_64"}}
{{- else if eq .Arch "arm64" -}}
{{$arch = "aarch64"}}
{{- end}}
{{$os := .OS}}
{{$ext := ".tar.gz"}}
{{- if HasPrefix .OS "ming" -}}
{{$os = "pc-windows-msvc.exe"}}
{{$ext = ".zip"}}
{{- else if eq .OS "darwin" -}}
{{$os = "apple-darwin"}}
{{- else -}}
{{$os = "unknown-linux-musl"}}
{{- end}}
https://github.com/openai/codex/releases/download/{{.Version}}/codex-code-mode-host-{{$arch}}-{{$os}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "vi",
			Repo:           "websocat",
			Name:           "websocat",
			Description:    "Command-line client for WebSockets, like netcat/socat but for WebSockets",
			BinaryTemplate: `websocat`,
			URLTemplate: `
{{$target := ""}}
{{- if eq .OS "linux" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-unknown-linux-musl"}}
	{{ else if eq .Arch "aarch64" -}}
		{{$target = "aarch64-unknown-linux-musl"}}
	{{- end -}}
{{- else if eq .OS "darwin" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-apple-darwin"}}
	{{ else if eq .Arch "arm64" -}}
		{{$target = "aarch64-apple-darwin"}}
	{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if eq .Arch "x86_64" -}}
		{{$target = "x86_64-pc-windows-gnu.exe"}}
	{{- end -}}
{{- end -}}
https://github.com/vi/websocat/releases/download/{{.Version}}/websocat.{{$target}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "github",
			Repo:        "copilot-cli",
			Name:        "copilot",
			Description: "GitHub Copilot CLI - AI-powered command line assistant",
			BinaryTemplate: `
{{$os := ""}}
{{$arch := ""}}
{{$ext := "tar.gz"}}
{{- if eq .OS "darwin" -}}
	{{$os = "darwin"}}
{{- else if eq .OS "linux" -}}
	{{$os = "linux"}}
{{- else if HasPrefix .OS "ming" -}}
	{{$os = "win32"}}
	{{$ext = "zip"}}
{{- end -}}
{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
	{{$arch = "x64"}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
	{{$arch = "arm64"}}
{{- end -}}
{{.Name}}-{{$os}}-{{$arch}}.{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "charmbracelet",
			Repo:        "crush",
			Name:        "crush",
			Description: "A delightful AI assistant for your terminal",
			URLTemplate: `
{{$arch := .Arch}}
{{- if eq .Arch "x86_64" -}}
	{{$arch = "x86_64"}}
{{- else if eq .Arch "aarch64" -}}
	{{$arch = "arm64"}}
{{- end -}}
{{$osStr := ""}}
{{$extStr := "tar.gz"}}
{{- if eq .OS "darwin" -}}
	{{$osStr = "Darwin"}}
{{- else if eq .OS "linux" -}}
	{{$osStr = "Linux"}}
{{- else if HasPrefix .OS "ming" -}}
	{{$osStr = "Windows"}}
	{{$extStr = "zip"}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "bluenviron",
			Repo:        "mediamtx",
			Name:        "mediamtx",
			Description: "Ready-to-use SRT / WebRTC / RTSP / RTMP / LL-HLS media server and media proxy that allows to read, publish, proxy, record and playback video and audio streams.",
			URLTemplate: `
{{$arch := .Arch}}
{{- if eq .Arch "x86_64" -}}
	{{$arch = "amd64"}}
{{- else if eq .Arch "aarch64" -}}
	{{$arch = "arm64"}}
{{- end -}}
{{$osStr := .OS}}
{{$extStr := "tar.gz"}}
{{- if HasPrefix .OS "ming" -}}
	{{$osStr = "windows"}}
	{{$extStr = "zip"}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.Version}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	// xq - XML to JSON/YAML converter
	tools = append(tools,
		Tool{
			Owner:       "sibprogrammer",
			Repo:        "xq",
			Name:        "xq",
			Description: "XML to JSON/YAML converter and query tool.",
			URLTemplate: `
{{$arch := .Arch}}
{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}
	{{$arch = "amd64"}}
{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}
	{{$arch = "arm64"}}
{{- end -}}
{{$osStr := ""}}
{{$extStr := "tar.gz"}}
{{- if eq .OS "darwin" -}}
	{{$osStr = "darwin"}}
{{- else if eq .OS "linux" -}}
	{{$osStr = "linux"}}
{{- else if HasPrefix .OS "ming" -}}
	{{$osStr = "windows"}}
	{{$extStr = "zip"}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{.Name}}_{{.VersionNumber}}_{{$osStr}}_{{$arch}}.{{$extStr}}`,
		})

	// hunk - AI-powered code review CLI
	tools = append(tools,
		Tool{
			Owner:          "modem-dev",
			Repo:           "hunk",
			Name:           "hunk",
			Description:    "AI-powered code review and diff tool.",
			BinaryTemplate: `hunk`,
			URLTemplate: `
{{$fileName := ""}}
{{- if eq .OS "darwin" -}}
  {{- if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
    {{$fileName = "hunkdiff-darwin-arm64.tar.gz"}}
  {{- else if eq .Arch "x86_64" -}}
    {{$fileName = "hunkdiff-darwin-x64.tar.gz"}}
  {{- else -}}
    {{$fileName = "hunkdiff-darwin-unsupported.tar.gz"}}
  {{- end -}}
{{- else if eq .OS "linux" -}}
  {{- if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}
    {{$fileName = "hunkdiff-linux-arm64.tar.gz"}}
  {{- else if eq .Arch "x86_64" -}}
    {{$fileName = "hunkdiff-linux-x64.tar.gz"}}
  {{- else -}}
    {{$fileName = "hunkdiff-linux-unsupported.tar.gz"}}
  {{- end -}}
{{- else if HasPrefix .OS "ming" -}}
  {{- if eq .Arch "x86_64" -}}
    {{$fileName = "hunkdiff-windows-x64.tar.gz"}}
  {{- else -}}
    {{$fileName = "hunkdiff-windows-unsupported.tar.gz"}}
  {{- end -}}
{{- else -}}
  {{$fileName = "hunkdiff-unsupported.tar.gz"}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "alexellis",
			Repo:           "vzzn",
			Name:           "vzzn",
			Description:    "Vision/OCR client for the toilgate LLM gateway.",
			BinaryTemplate: `vzzn`,
			URLTemplate: `
{{$fileName := "vzzn-unsupported"}}
{{- if eq .OS "darwin" -}}
	{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}{{$fileName = "vzzn-darwin"}}{{- else if or (eq .Arch "arm64") (eq .Arch "aarch64") -}}{{$fileName = "vzzn-darwin-arm64"}}{{- end -}}
{{- else if eq .OS "linux" -}}
	{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}{{$fileName = "vzzn"}}{{- else if or (eq .Arch "aarch64") (eq .Arch "arm64") -}}{{$fileName = "vzzn-arm64"}}{{- else if eq .Arch "armv7l" -}}{{$fileName = "vzzn-armhf"}}{{- end -}}
{{- else if HasPrefix .OS "ming" -}}
	{{- if or (eq .Arch "x86_64") (eq .Arch "amd64") -}}{{$fileName = "vzzn.exe"}}{{- end -}}
{{- end -}}
https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/{{$fileName}}`,
		})

	tools = append(tools,
		Tool{
			Owner:       "hatoo",
			Repo:        "oha",
			Name:        "oha",
			Description: "HTTP load generator inspired by rakyll/hey with a tui animation.",
			BinaryTemplate: `
 					{{$os := .OS}}
 					{{$arch := .Arch}}
 					{{$ext := ""}}
 					{{- if eq .OS "darwin" -}}
 						{{$os = "macos"}}
 					{{- else if HasPrefix .OS "ming" -}}
 						{{$os = "windows"}}
 						{{$ext = ".exe"}}
 					{{- end -}}

 					{{- if eq .Arch "aarch64" -}}
 						{{$arch = "arm64"}}
 					{{- else if eq .Arch "x86_64" -}}
 						{{$arch = "amd64"}}
 					{{- end -}}

 					{{.Name}}-{{$os}}-{{$arch}}{{$ext}}
 					`,
		})

	tools = append(tools,
		Tool{
			Owner:       "wader",
			Repo:        "fq",
			Name:        "fq",
			Description: "jq for binary formats - a tool, language and decoders for working with binary data.",
			URLTemplate: `
 					{{$os := .OS}}
 					{{$arch := .Arch}}
 					{{$ext := "tar.gz"}}
 					{{- if eq .OS "darwin" -}}
 						{{$os = "macos"}}
 						{{$ext = "zip"}}
 					{{- else if HasPrefix .OS "ming" -}}
 						{{$os = "windows"}}
 						{{$ext = "zip"}}
 					{{- end -}}

 					{{- if eq .Arch "aarch64" -}}
 						{{$arch = "arm64"}}
 					{{- else if eq .Arch "x86_64" -}}
 						{{$arch = "amd64"}}
 					{{- end -}}

 					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/fq_{{.VersionNumber}}_{{$os}}_{{$arch}}.{{$ext}}
 					`,
			BinaryTemplate: `fq`,
		})

	tools = append(tools,
		Tool{
			Owner: "nklmilojevic",
			Repo:  "sofka",
			Name:  "sofka",
			// v0.29.10 (latest) ships no binaries, only source archives, so
			// pinned at v0.29.9. Transient: unpin once binaries are restored.
			// Upstream issue tracker: https://github.com/nklmilojevic/sofka
			Version:     "v0.29.9",
			Description: "A Kubernetes TUI that tells you why it's broken.",
			URLTemplate: `
					{{$os := "unknown-linux-gnu"}}
					{{$arch := .Arch}}
					{{- if eq .OS "darwin" -}}
						{{$os = "apple-darwin"}}
					{{- else if HasPrefix .OS "ming" -}}
						{{$os = "pc-windows-msvc"}}
					{{- end -}}

					{{- if eq .Arch "aarch64" -}}
						{{$arch = "aarch64"}}
					{{- else if eq .Arch "arm64" -}}
						{{$arch = "aarch64"}}
					{{- else if eq .Arch "x86_64" -}}
						{{$arch = "x86_64"}}
					{{- end -}}

					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/sofka-{{.Version}}-{{$arch}}-{{$os}}.tar.gz
					`,
			BinaryTemplate: `sofka`,
		})

	tools = append(tools,
		Tool{
			Owner:       "mvdan",
			Repo:        "sh",
			Name:        "shfmt",
			Description: "A shell parser, formatter, and interpreter (sh/bash/mksh)",
			BinaryTemplate: `
					{{$os := .OS}}
					{{$arch := .Arch}}
					{{$ext := ""}}

					{{- if HasPrefix .OS "ming" -}}
						{{$os = "windows"}}
						{{$ext = ".exe"}}
					{{- end -}}

					{{- if eq .Arch "x86_64" -}}
						{{$arch = "amd64"}}
					{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
						{{$arch = "arm64"}}
					{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
						{{$arch = "arm"}}
					{{- end -}}

					{{.Name}}_{{.Version}}_{{$os}}_{{$arch}}{{$ext}}`,
		})

	tools = append(tools,
		Tool{
			Owner:          "koalaman",
			Repo:           "shellcheck",
			Name:           "shellcheck",
			Description:    "A static analysis tool for shell scripts",
			BinaryTemplate: `shellcheck`,
			URLTemplate: `
					{{$target := ""}}
					{{$ext := "tar.gz"}}
					{{- if eq .OS "linux" -}}
						{{- if eq .Arch "x86_64" -}}
							{{$target = ".linux.x86_64"}}
						{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$target = ".linux.aarch64"}}
						{{- end -}}
					{{- else if eq .OS "darwin" -}}
						{{- if eq .Arch "x86_64" -}}
							{{$target = ".darwin.x86_64"}}
						{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
							{{$target = ".darwin.aarch64"}}
						{{- end -}}
					{{- else if HasPrefix .OS "ming" -}}
						{{- if eq .Arch "x86_64" -}}
							{{$ext = "zip"}}
							{{$target = ""}}
						{{- end -}}
					{{- end -}}

					https://github.com/{{.Owner}}/{{.Repo}}/releases/download/{{.Version}}/shellcheck-{{.Version}}{{$target}}.{{$ext}}`,
		})

	// OCI-extracted tools: the binary is pulled from an OCI image
	// instead of a GitHub release. These are also available through
	// "arkade oci install".
	ociTools := []Tool{
		{
			Owner:       "alexellis",
			Repo:        "oidc-cli",
			Name:        "oidc-cli",
			Description: "OAuth/OpenID Connect client for testing OIDC flows from the command line",
			BinaryTemplate: `
									{{$arch := .Arch}}
									{{$name := "oidc-cli"}}

									{{- if eq .Arch "x86_64" -}}
									{{- else if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
										{{$name = "oidc-cli-arm64"}}
									{{- else if (or (eq .Arch "armv6l") (eq .Arch "armv7l")) -}}
										{{$name = "oidc-cli-armhf"}}
									{{- end -}}

									{{- if HasPrefix .OS "ming" -}}
										{{$name = "oidc-cli.exe"}}
									{{- else if eq .OS "darwin" -}}
										{{- if (or (eq .Arch "aarch64") (eq .Arch "arm64")) -}}
											{{$name = "oidc-cli-darwin-arm64"}}
										{{- else -}}
											{{$name = "oidc-cli-darwin"}}
										{{- end -}}
									{{- end -}}

									{{$name}}`,
		},
		{
			Name:        "vmmeter",
			Description: "Metering and telemetry for Slicer virtual machines",
			OCIImage:    "ghcr.io/openfaasltd/vmmeter",
		},
		{
			Name:        "slicer",
			Description: "Create and manage Firecracker microVMs",
			OCIImage:    "ghcr.io/openfaasltd/slicer",
		},
		{
			Name:        "superterm",
			Description: "Run and manage coding agents in hosted terminal sessions",
			OCIImage:    "ghcr.io/openfaasltd/superterm",
		},
		{
			Name:        "kullu",
			Description: "Self-hosted file sharing and drop for teams",
			OCIImage:    "ghcr.io/openfaasltd/kullu",
		},
		{
			Name:        "k3sup-pro",
			Description: "Extended edition of k3sup with enterprise support features",
			OCIImage:    "ghcr.io/openfaasltd/k3sup-pro",
		},
		{
			Name:        "slicer-agent",
			Description: "Agent for managing Slicer microVMs on remote hosts",
			OCIImage:    "ghcr.io/openfaasltd/slicer-agent",
		},
		{
			Name:        "signet",
			Description: "Lightweight OpenID Connect provider for agents and automation",
			OCIImage:    "ghcr.io/openfaasltd/signet",
		},
		{
			Name:        "toilgate",
			Description: "Agent CLI for Toilgate models",
			OCIImage:    "ghcr.io/openfaasltd/toilgate",
		},
	}
	tools = append(tools, ociTools...)

	return tools
}
