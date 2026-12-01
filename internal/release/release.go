// Package release builds reproducible bygit archives from committed source.
// macOS archives are ad-hoc signed; Windows archives are unsigned.
package release

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Run executes the bygit-release command in directory. An empty directory uses
// the process working directory.
func Run(ctx context.Context, arguments []string, directory string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("bygit-release", flag.ContinueOnError)
	flags.SetOutput(stderr)
	version := flags.String("version", "", "release version, for example 0.1.0")
	platform := flags.String("platform", "", "comma-separated MyGo targets")
	output := flags.String("output", "dist", "archive output directory")
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if *version == "" || *platform == "" || flags.NArg() != 0 {
		return fmt.Errorf("usage: bygit-release -version VERSION -platform GOOS/GOARCH[,GOOS/GOARCH...] [-output DIRECTORY]")
	}
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`).MatchString(*version) {
		return fmt.Errorf("invalid version %q: use MAJOR.MINOR.PATCH with an optional prerelease", *version)
	}
	targets := strings.Split(*platform, ",")
	for _, target := range targets {
		switch target {
		case "darwin/universal", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64":
		default:
			return fmt.Errorf("unsupported release target %q", target)
		}
	}
	rootBytes, err := git(ctx, directory, "rev-parse", "--show-toplevel")
	if err != nil {
		return err
	}
	root := strings.TrimSpace(string(rootBytes))
	status, err := git(ctx, root, "status", "--porcelain")
	if err != nil {
		return err
	}
	if len(status) != 0 {
		return fmt.Errorf("repository has uncommitted changes; commit or stash them before releasing")
	}
	temporary, err := os.MkdirTemp("", "bygit-release-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporary)
	source := filepath.Join(temporary, "source")
	if err := os.Mkdir(source, 0o755); err != nil {
		return err
	}
	archive := filepath.Join(temporary, "source.zip")
	if _, err := git(ctx, root, "archive", "--format=zip", "-o", archive, "HEAD"); err != nil {
		return err
	}
	if err := extract(archive, source); err != nil {
		return fmt.Errorf("extract committed source: %w", err)
	}
	if err := setVersion(filepath.Join(source, "mygo.json"), *version); err != nil {
		return err
	}
	build := filepath.Join(temporary, "build")
	command := exec.CommandContext(ctx, "go", "tool", "mygo", "build", "-platform", *platform, "-o", build, "-sign", "-", "-skip-dmg", "-skip-installer", "-skip-notarize")
	command.Dir = source
	command.Stdout = stdout
	command.Stderr = stderr
	command.Env = append(os.Environ(), "CGO_ENABLED=0", "GOFLAGS=-buildvcs=false", "GOWORK=off", "MYGO_LDFLAGS=-buildid=")
	if err := command.Run(); err != nil {
		return fmt.Errorf("go tool mygo build: %w", err)
	}
	epochBytes, err := git(ctx, root, "show", "-s", "--format=%ct", "HEAD")
	if err != nil {
		return err
	}
	epoch, err := strconv.ParseInt(strings.TrimSpace(string(epochBytes)), 10, 64)
	if err != nil {
		return fmt.Errorf("read commit timestamp: %w", err)
	}
	if !filepath.IsAbs(*output) {
		*output = filepath.Join(directory, *output)
	}
	if err := os.MkdirAll(*output, 0o755); err != nil {
		return err
	}
	var archives []string
	for _, target := range targets {
		var files []archiveFile
		var name string
		switch target {
		case "windows/amd64", "windows/arm64":
			architecture := strings.TrimPrefix(target, "windows/")
			executable := filepath.Join(build, "windows-"+architecture, "bygit.exe")
			files = []archiveFile{{name: "bygit.exe", path: executable, mode: 0o755}, {name: "LICENSE", path: filepath.Join(source, "LICENSE"), mode: 0o644}, {name: "README.md", path: filepath.Join(source, "README.md"), mode: 0o644}}
			name = "bygit-" + *version + "-windows-" + architecture + ".zip"
		case "darwin/universal", "darwin/amd64", "darwin/arm64":
			architecture := strings.TrimPrefix(target, "darwin/")
			application := filepath.Join(build, "darwin-"+architecture, "bygit.app")
			files, err = bundleFiles(application, "bygit.app")
			if err != nil {
				return err
			}
			files = append(files, archiveFile{name: "LICENSE", path: filepath.Join(source, "LICENSE"), mode: 0o644}, archiveFile{name: "README.md", path: filepath.Join(source, "README.md"), mode: 0o644})
			name = "bygit-" + *version + "-macos-" + architecture + ".zip"
		default:
			return fmt.Errorf("unsupported release target %q", target)
		}
		if err := writeArchive(filepath.Join(*output, name), files, time.Unix(epoch, 0)); err != nil {
			return err
		}
		archives = append(archives, name)
		fmt.Fprintln(stdout, filepath.Join(*output, name))
	}
	if err := writeChecksums(*output, archives); err != nil {
		return err
	}
	return nil
}

func writeChecksums(directory string, archives []string) error {
	sort.Strings(archives)
	var contents strings.Builder
	for _, name := range archives {
		archive, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			return err
		}
		fmt.Fprintf(&contents, "%x  %s\n", sha256.Sum256(archive), name)
	}
	if err := os.WriteFile(filepath.Join(directory, "SHA256SUMS"), []byte(contents.String()), 0o644); err != nil {
		return fmt.Errorf("write checksums: %w", err)
	}
	return nil
}

func git(ctx context.Context, directory string, arguments ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "git", arguments...)
	command.Dir = directory
	output, err := command.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(arguments, " "), err, strings.TrimSpace(string(output)))
	}
	return output, nil
}

func setVersion(path, version string) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read MyGo configuration: %w", err)
	}
	var configuration map[string]any
	if err := json.Unmarshal(contents, &configuration); err != nil {
		return fmt.Errorf("parse MyGo configuration: %w", err)
	}
	configuration["version"] = version
	contents, err = json.MarshalIndent(configuration, "", "  ")
	if err != nil {
		return err
	}
	contents = append(contents, '\n')
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		return fmt.Errorf("write MyGo configuration: %w", err)
	}
	return nil
}

func extract(path, destination string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer archive.Close()
	for _, file := range archive.File {
		name := filepath.Clean(filepath.FromSlash(file.Name))
		if name == "." || filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
			return fmt.Errorf("unsafe source path %q", file.Name)
		}
		target := filepath.Join(destination, name)
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		reader, err := file.Open()
		if err != nil {
			return err
		}
		writer, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, file.Mode().Perm())
		if err != nil {
			reader.Close()
			return err
		}
		_, copyErr := io.Copy(writer, reader)
		closeErr := writer.Close()
		reader.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

func bundleFiles(root, prefix string) ([]archiveFile, error) {
	var files []archiveFile
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == root {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		name := prefix + "/" + filepath.ToSlash(relative)
		if entry.IsDir() {
			name += "/"
		}
		files = append(files, archiveFile{name: name, path: path, mode: info.Mode()})
		return nil
	})
	return files, err
}

type archiveFile struct {
	name string
	path string
	mode os.FileMode
}

func writeArchive(path string, files []archiveFile, modified time.Time) error {
	output, err := os.Create(path)
	if err != nil {
		return err
	}
	archive := zip.NewWriter(output)
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	for _, file := range files {
		var contents []byte
		if file.mode&os.ModeSymlink != 0 {
			target, err := os.Readlink(file.path)
			if err != nil {
				archive.Close()
				output.Close()
				return err
			}
			contents = []byte(target)
		} else if !file.mode.IsDir() {
			contents, err = os.ReadFile(file.path)
			if err != nil {
				archive.Close()
				output.Close()
				return err
			}
		}
		header := &zip.FileHeader{Name: file.name, Method: zip.Deflate}
		header.SetModTime(modified)
		header.SetMode(file.mode)
		writer, err := archive.CreateHeader(header)
		if err != nil {
			archive.Close()
			output.Close()
			return err
		}
		if _, err := writer.Write(contents); err != nil {
			archive.Close()
			output.Close()
			return err
		}
	}
	if err := archive.Close(); err != nil {
		output.Close()
		return err
	}
	return output.Close()
}
