package release_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/macho"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestReleaseBuildsWindowsArchivesFromCommittedSource(t *testing.T) {
	const version = "0.1.0-rc.1"
	if testing.Short() {
		t.Skip("builds real release archives")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	run(t, repository, nil, tool, "-version", version, "-platform", "windows/amd64,windows/arm64", "-output", output)

	targets := []struct {
		arch    string
		machine uint16
	}{
		{arch: "amd64", machine: pe.IMAGE_FILE_MACHINE_AMD64},
		{arch: "arm64", machine: pe.IMAGE_FILE_MACHINE_ARM64},
	}
	names := make([]string, 0, len(targets))
	for _, target := range targets {
		name := fmt.Sprintf("bygit-%s-windows-%s.zip", version, target.arch)
		names = append(names, name)
		archive := openArchive(t, filepath.Join(output, name))
		assertArchiveEntries(t, archive, []string{"LICENSE", "README.md", "bygit.exe"})
		executable := readArchiveFile(t, archive, "bygit.exe")
		if !bytes.HasPrefix(executable, []byte("MZ")) {
			t.Fatalf("%s is not a Windows executable (starts %q)", name, executable[:min(len(executable), 2)])
		}
		assertPEArchitecture(t, executable, target.machine)
		if !bytes.Contains(executable, utf16LE(version)) {
			t.Fatalf("%s does not contain the UTF-16LE version %q", name, version)
		}
		if !bytes.Contains(executable, []byte("0.1.0.0")) {
			t.Fatalf("%s does not contain the normalized manifest version 0.1.0.0", name)
		}
		if license := readArchiveFile(t, archive, "LICENSE"); !bytes.Contains(license, []byte("MIT License")) {
			t.Fatalf("%s LICENSE does not contain the MIT license", name)
		}
		if readme := readArchiveFile(t, archive, "README.md"); !bytes.Contains(readme, []byte("bygit")) {
			t.Fatalf("%s README does not identify bygit", name)
		}
		archive.Close()
	}
	sort.Strings(names)
	assertChecksums(t, output, names...)
}

func TestReleaseBuildsMacOSArchivesFromCommittedSource(t *testing.T) {
	const version = "0.1.0-rc.1"
	if testing.Short() {
		t.Skip("builds real release archives")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("MyGo creates and signs macOS apps on macOS")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	run(t, repository, nil, tool, "-version", version, "-platform", "darwin/universal,darwin/amd64,darwin/arm64", "-output", output)

	const executableName = "bygit.app/Contents/MacOS/bygit"
	entries := []string{
		"LICENSE",
		"README.md",
		"bygit.app/Contents/",
		"bygit.app/Contents/Info.plist",
		"bygit.app/Contents/MacOS/",
		"bygit.app/Contents/MacOS/bygit",
		"bygit.app/Contents/PkgInfo",
		"bygit.app/Contents/Resources/",
		"bygit.app/Contents/_CodeSignature/",
		"bygit.app/Contents/_CodeSignature/CodeResources",
	}
	targets := []struct {
		arch string
		cpus []macho.Cpu
	}{
		{arch: "universal", cpus: []macho.Cpu{macho.CpuAmd64, macho.CpuArm64}},
		{arch: "amd64", cpus: []macho.Cpu{macho.CpuAmd64}},
		{arch: "arm64", cpus: []macho.Cpu{macho.CpuArm64}},
	}
	names := make([]string, 0, len(targets))
	for _, target := range targets {
		name := fmt.Sprintf("bygit-%s-macos-%s.zip", version, target.arch)
		names = append(names, name)
		archive := openArchive(t, filepath.Join(output, name))
		assertArchiveEntries(t, archive, entries)
		executable := readArchiveFile(t, archive, executableName)
		assertMachOArchitectures(t, executable, target.cpus...)
		for _, file := range archive.File {
			if file.Name == executableName && file.Mode()&0o111 == 0 {
				t.Fatalf("%s executable mode = %v, want executable bits", name, file.Mode())
			}
		}
		plist := readArchiveFile(t, archive, "bygit.app/Contents/Info.plist")
		if got := bytes.Count(plist, []byte("<string>"+version+"</string>")); got != 2 {
			t.Fatalf("%s Info.plist version entries = %d, want 2", name, got)
		}
		for _, required := range []string{"<key>LSMinimumSystemVersion</key>", "<string>12.0</string>"} {
			if !bytes.Contains(plist, []byte(required)) {
				t.Fatalf("%s Info.plist does not contain %q", name, required)
			}
		}
		if license := readArchiveFile(t, archive, "LICENSE"); !bytes.Contains(license, []byte("MIT License")) {
			t.Fatalf("%s LICENSE does not contain the MIT license", name)
		}
		if readme := readArchiveFile(t, archive, "README.md"); !bytes.Contains(readme, []byte("bygit")) {
			t.Fatalf("%s README does not identify bygit", name)
		}
		archive.Close()
	}
	sort.Strings(names)
	assertChecksums(t, output, names...)
}

func TestReleaseArchivesAreReproducibleAndChecksummed(t *testing.T) {
	if testing.Short() {
		t.Skip("builds real release archives")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	firstOutput := filepath.Join(t.TempDir(), "first")
	secondOutput := filepath.Join(t.TempDir(), "second")
	arguments := []string{"-version", "0.1.0", "-platform", "windows/amd64,windows/arm64"}
	run(t, repository, nil, tool, append(arguments, "-output", firstOutput)...)
	run(t, repository, nil, tool, append(arguments, "-output", secondOutput)...)

	names := []string{"bygit-0.1.0-windows-amd64.zip", "bygit-0.1.0-windows-arm64.zip"}
	for _, name := range names {
		first, err := os.ReadFile(filepath.Join(firstOutput, name))
		if err != nil {
			t.Fatal(err)
		}
		second, err := os.ReadFile(filepath.Join(secondOutput, name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(first, second) {
			t.Fatalf("%s from the same commit differs: first SHA-256 %x, second %x", name, sha256.Sum256(first), sha256.Sum256(second))
		}
	}
	assertChecksums(t, firstOutput, names...)
}

func TestReleaseRejectsUncommittedSource(t *testing.T) {
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	readme := filepath.Join(repository, "README.md")
	if err := os.WriteFile(readme, []byte("uncommitted release notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "dist")

	diagnostic := runFailure(t, repository, tool, "-version", "0.1.0", "-platform", "windows/amd64", "-output", output)
	if !strings.Contains(diagnostic, "uncommitted") {
		t.Fatalf("release error = %q, want an uncommitted-source explanation", diagnostic)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("release created output for uncommitted source: %v", err)
	}
}

func TestMacOSReleaseArchivesAreReproducible(t *testing.T) {
	if testing.Short() {
		t.Skip("builds real release archives")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("MyGo signs macOS apps on macOS")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	firstOutput := filepath.Join(t.TempDir(), "first")
	secondOutput := filepath.Join(t.TempDir(), "second")
	arguments := []string{"-version", "0.1.0", "-platform", "darwin/universal"}
	run(t, repository, nil, tool, append(arguments, "-output", firstOutput)...)
	run(t, repository, nil, tool, append(arguments, "-output", secondOutput)...)

	const name = "bygit-0.1.0-macos-universal.zip"
	first, err := os.ReadFile(filepath.Join(firstOutput, name))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(secondOutput, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("two macOS archives from the same commit differ: first SHA-256 %x, second %x", sha256.Sum256(first), sha256.Sum256(second))
	}
	assertChecksums(t, firstOutput, name)
}

func TestReleaseRejectsUnsafeVersion(t *testing.T) {
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	diagnostic := runFailure(t, repository, tool, "-version", "../../escape", "-platform", "windows/amd64", "-output", output)
	if !strings.Contains(diagnostic, "invalid version") {
		t.Fatalf("release error = %q, want an invalid-version explanation", diagnostic)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("release created output for an unsafe version: %v", err)
	}
}

func TestReleaseRejectsUnsupportedTargetBeforeBuilding(t *testing.T) {
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	diagnostic := runFailure(t, repository, tool, "-version", "0.1.0", "-platform", "linux/amd64", "-output", output)
	if !strings.Contains(diagnostic, "unsupported release target") {
		t.Fatalf("release error = %q, want an unsupported-target explanation", diagnostic)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("release created output for an unsupported target: %v", err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	return strings.TrimSpace(run(t, "", nil, "git", "rev-parse", "--show-toplevel"))
}

func buildReleaseTool(t *testing.T, root string) string {
	t.Helper()
	name := "bygit-release"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	run(t, root, nil, "go", "build", "-o", path, "./cmd/bygit-release")
	return path
}

func committedCopy(t *testing.T, root string) string {
	t.Helper()
	repository := filepath.Join(t.TempDir(), "source")
	if err := os.MkdirAll(repository, 0o755); err != nil {
		t.Fatal(err)
	}
	paths := strings.Split(strings.TrimSpace(run(t, root, nil, "git", "ls-files", "-co", "--exclude-standard")), "\n")
	for _, name := range paths {
		if name == "" {
			continue
		}
		contents, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		destination := filepath.Join(repository, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(destination, contents, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(t, repository, nil, "git", "init", "--quiet")
	run(t, repository, nil, "git", "config", "user.name", "Release Test")
	run(t, repository, nil, "git", "config", "user.email", "{{EMAIL_17c0c9e9}}")
	run(t, repository, nil, "git", "add", ".")
	run(t, repository, nil, "git", "commit", "--quiet", "-m", "release fixture")
	return repository
}

func run(t *testing.T, directory string, extraEnv []string, name string, arguments ...string) string {
	t.Helper()
	command := exec.Command(name, arguments...)
	command.Dir = directory
	command.Env = append(os.Environ(), extraEnv...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s: %v\n%s", name, strings.Join(arguments, " "), err, output)
	}
	return string(output)
}

func runFailure(t *testing.T, directory string, name string, arguments ...string) string {
	t.Helper()
	command := exec.Command(name, arguments...)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("%s %s unexpectedly succeeded\n%s", name, strings.Join(arguments, " "), output)
	}
	return string(output)
}

func openArchive(t *testing.T, path string) *zip.ReadCloser {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	return archive
}

func archiveNames(archive *zip.ReadCloser) []string {
	names := make([]string, 0, len(archive.File))
	for _, file := range archive.File {
		names = append(names, file.Name)
	}
	return names
}

func assertArchiveEntries(t *testing.T, archive *zip.ReadCloser, want []string) {
	t.Helper()
	got := archiveNames(archive)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("archive entries = %v, want %v", got, want)
	}
	if !sort.StringsAreSorted(got) {
		t.Fatalf("archive entries are not sorted: %v", got)
	}
}

func assertChecksums(t *testing.T, output string, names ...string) {
	t.Helper()
	var want strings.Builder
	for _, name := range names {
		contents, err := os.ReadFile(filepath.Join(output, name))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "%x  %s\n", sha256.Sum256(contents), name)
	}
	checksums, err := os.ReadFile(filepath.Join(output, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	if string(checksums) != want.String() {
		t.Fatalf("SHA256SUMS = %q, want %q", checksums, want.String())
	}
}

func assertPEArchitecture(t *testing.T, executable []byte, want uint16) {
	t.Helper()
	file, err := pe.NewFile(bytes.NewReader(executable))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if file.Machine != want {
		t.Fatalf("PE machine = %#x, want %#x", file.Machine, want)
	}
}

func assertMachOArchitectures(t *testing.T, executable []byte, want ...macho.Cpu) {
	t.Helper()
	var got []macho.Cpu
	if bytes.HasPrefix(executable, []byte{0xca, 0xfe, 0xba, 0xbe}) {
		fat, err := macho.NewFatFile(bytes.NewReader(executable))
		if err != nil {
			t.Fatal(err)
		}
		defer fat.Close()
		for _, arch := range fat.Arches {
			got = append(got, arch.Cpu)
		}
	} else {
		file, err := macho.NewFile(bytes.NewReader(executable))
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		got = append(got, file.Cpu)
	}
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
	if len(got) != len(want) {
		t.Fatalf("Mach-O architectures = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Mach-O architectures = %v, want %v", got, want)
		}
	}
}

func utf16LE(value string) []byte {
	units := utf16.Encode([]rune(value))
	data := make([]byte, len(units)*2)
	for i, unit := range units {
		binary.LittleEndian.PutUint16(data[i*2:], unit)
	}
	return data
}

func readArchiveFile(t *testing.T, archive *zip.ReadCloser, name string) []byte {
	t.Helper()
	for _, file := range archive.File {
		if file.Name != name {
			continue
		}
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		contents, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		return contents
	}
	t.Fatalf("archive does not contain %s", name)
	return nil
}
