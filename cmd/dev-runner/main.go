// Command dev-runner wraps a first-party Zadig service for local development.
//
// Usage:
//   dev-runner --service aslan --envfile ./dev-env/aslan.env
//
// What it does:
//   1. Loads the .env file (KEY=VALUE lines) into the process env.
//   2. Calls fsutil.Chroot to the Zadig project root, so that files the
//      services read via fsutil.Root() (e.g. /etc/encryption/aes) resolve
//      to <project>/etc/encryption/...  This is the file-mounted secret
//      pattern from the Helm chart, replicated locally.
//   3. Re-execs the actual compiled service binary with the merged env.
//
// This file is dev-only and is not part of the deployed Zadig image.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	fsutil "github.com/koderover/zadig/v2/pkg/util/fs"
)

func main() {
	var (
		service string
		envFile string
		rootDir string
	)
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--service", "-s":
			i++
			service = args[i]
		case "--envfile", "-e":
			i++
			envFile = args[i]
		case "--root", "-r":
			i++
			rootDir = args[i]
		case "-h", "--help":
			fmt.Fprintln(os.Stderr, "Usage: dev-runner --service <name> --envfile <file> [--root <dir>]")
			os.Exit(0)
		}
	}
	if service == "" || envFile == "" {
		fmt.Fprintln(os.Stderr, "missing --service or --envfile")
		os.Exit(2)
	}
	if rootDir == "" {
		// default: project root (assumes dev-runner runs from project root)
		wd, _ := os.Getwd()
		rootDir = wd
	}

	// Load env file into process env
	if err := loadEnvFile(envFile); err != nil {
		fmt.Fprintf(os.Stderr, "loadEnvFile %s: %v\n", envFile, err)
		os.Exit(1)
	}

	// Chroot the fsutil root to the project, so that paths like
	// etc/encryption/aes resolve to <project>/etc/encryption/aes.
	fsutil.Chroot(rootDir)

	// Locate the compiled service binary: ./dev/<service>
	binPath := filepath.Join(rootDir, "dev", service)
	if _, err := os.Stat(binPath); err != nil {
		fmt.Fprintf(os.Stderr, "binary not found at %s — build it first with: go build -o dev/%s ./cmd/%s\n", binPath, service, service)
		os.Exit(1)
	}

	// Re-exec the service binary with the merged env.
	cmd := exec.Command(binPath)
	cmd.Env = os.Environ()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		os.Exit(cmd.ProcessState.ExitCode())
	}
}

func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexAny(line, "=")
		if idx < 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		// strip surrounding quotes
		if len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		_ = os.Setenv(key, val)
	}
	return scanner.Err()
}
