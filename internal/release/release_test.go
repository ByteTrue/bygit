package release_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestReleaseBuildsWindowsArchiveFromCommittedSource(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a real release archive")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	run(t, repository, nil, tool, "-version", "0.1.0", "-platform", "windows/amd64", "-output", output)

	archive := openArchive(t, filepath.Join(output, "bygit-0.1.0-windows-amd64.zip"))
	defer archive.Close()
	want := []string{"LICENSE", "README.md", "bygit.exe"}
	if got := archiveNames(archive); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("archive entries = %v, want %v", got, want)
	}
	executable := readArchiveFile(t, archive, "bygit.exe")
	if !bytes.HasPrefix(executable, []byte("MZ")) {
		t.Fatalf("bygit.exe is not a Windows executable (starts %q)", executable[:min(len(executable), 2)])
	}
	if license := readArchiveFile(t, archive, "LICENSE"); !bytes.Contains(license, []byte("MIT License")) {
		t.Fatalf("archive LICENSE does not contain the MIT license")
	}
	if readme := readArchiveFile(t, archive, "README.md"); !bytes.Contains(readme, []byte("bygit")) {
		t.Fatalf("archive README does not identify bygit")
	}
}

func TestReleaseBuildsMacOSUniversalArchive(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a real release archive")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("MyGo creates and signs universal macOS apps on macOS")
	}
	root := repositoryRoot(t)
	tool := buildReleaseTool(t, root)
	repository := committedCopy(t, root)
	output := filepath.Join(t.TempDir(), "dist")

	run(t, repository, nil, tool, "-version", "0.1.0", "-platform", "darwin/universal", "-output", output)

	archive := openArchive(t, filepath.Join(output, "bygit-0.1.0-macos-universal.zip"))
	defer archive.Close()
	const executableName = "bygit.app/Contents/MacOS/bygit"
	executable := readArchiveFile(t, archive, executableName)
	if !bytes.HasPrefix(executable, []byte{0xca, 0xfe, 0xba, 0xbe}) {
		t.Fatalf("macOS executable is not a universal Mach-O binary")
	}
	for _, file := range archive.File {
		if file.Name == executableName && file.Mode()&0o111 == 0 {
			t.Fatalf("macOS executable mode = %v, want executable bits", file.Mode())
		}
	}
	readArchiveFile(t, archive, "bygit.app/Contents/Info.plist")
	readArchiveFile(t, archive, "LICENSE")
	readArchiveFile(t, archive, "README.md")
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
	arguments := []string{"-version", "0.1.0", "-platform", "windows/amd64"}
	run(t, repository, nil, tool, append(arguments, "-output", firstOutput)...)
	run(t, repository, nil, tool, append(arguments, "-output", secondOutput)...)

	const name = "bygit-0.1.0-windows-amd64.zip"
	first, err := os.ReadFile(filepath.Join(firstOutput, name))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(secondOutput, name))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("two archives from the same commit differ: first SHA-256 %x, second %x", sha256.Sum256(first), sha256.Sum256(second))
	}
	checksums, err := os.ReadFile(filepath.Join(firstOutput, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("%x  %s\n", sha256.Sum256(first), name)
	if string(checksums) != want {
		t.Fatalf("SHA256SUMS = %q, want %q", checksums, want)
	}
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
	sort.Strings(names)
	return names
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
