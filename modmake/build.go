package main

import (
	"bytes"
	"fmt"
	"text/template"

	. "github.com/saylorsolutions/modmake" //nolint:staticcheck
	"github.com/saylorsolutions/modmake/pkg/git"
)

const (
	version = "0.1.0"
	debHome = "/opt/service"
	debUser = "service"
)

var (
	// Tool versions are changed here.
	versions = EnvMap{
		"nfpm": "v2.44.2",
		"buf":  "v1.64.0",
	}
)

func tools(b *Build) {
	b.Tools().DependsOnRunner("install-nfpm", "Installs an easy to use deb builder",
		Go().Install(F("github.com/goreleaser/nfpm/v2/cmd/nfpm@${nfpm}", versions)))
	b.Tools().DependsOnRunner("install-buf", "Installs buf, the alternative to protoc",
		Go().Install(F("github.com/bufbuild/buf/cmd/buf@${buf}", versions)))
}

func main() {
	b := NewBuild()
	b.LintLatest().EnableSecurityScanning()
	tools(b)
	b.AddNewStep("update-deps", "Updates dependencies", Go().Command("get", "-u", "./..."))
	b.Generate().DependsOnRunner("gen-proto", "Generates protobuf client and server stubs",
		Script(
			RemoveDir("foundation/proto"),
			Exec(Go().GOBIN().Join("buf").String(), "generate"),
			Go().ModTidy(),
		))

	service := NewAppBuild("service", "app/service", version)
	debVariant := service.Variant("linux", "amd64").Build(func(gb *GoBuild) {
		gb.CgoEnabled(false).StripDebugSymbols().
			SetVariable("main", "gitCommit", git.CommitHash()).
			SetVariable("main", "gitBranch", git.BranchName()).
			SetVariable("main", "version", version)
	})
	nfpmPackage(debVariant)
	serviceBuild := service.AsBuild()
	serviceBuild.AddNewStep("run", "Runs the service using local configuration",
		Go().Run(".").WorkDir("app/service").CaptureStdin())

	b.ImportAndLink("service", serviceBuild)
	b.Execute()
}

func nfpmPackage(v *AppVariant) {
	processNfpmTemplate()
	v.Package(func(binaryPath, destDir PathString, app, variant, version string) Task {
		return Exec(Go().GOBIN().Join("nfpm").String(), "package").
			LeadingArg("-f", "nfpm.deb.yaml").
			LeadingArg("-t", destDir.Join(fmt.Sprintf("service-%s.deb", version)).String()).
			Env("VERSION", version).
			Env("BINARY_PATH", binaryPath.String()).
			Env("BINARY_NAME", binaryPath.Base().String()).
			Env("SERVICE_HOME", debHome).
			Task()
	})
}

func processNfpmTemplate() {
	data, err := Path("nfpm.deb.yaml.got").ReadFile()
	if err != nil {
		panic(err)
	}
	t := template.Must(template.New("nfpm").Parse(string(data)))
	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"owner": debUser,
	})
	if err != nil {
		panic(err)
	}
	err = Path("nfpm.deb.yaml").WriteFile(buf.Bytes(), 0600)
	if err != nil {
		panic(err)
	}
}
