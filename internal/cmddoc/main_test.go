/*
Copyright © 2022 Dyego Alexandre Eugenio github@dyego.com.br

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRun checks run writes the index, the global flags page and a page per command, and removes a
// page of a command that no longer exists.
func TestRun(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, "removed-command.md")
	if err := os.WriteFile(stale, []byte("old"), 0o600); err != nil {
		t.Fatalf("writing %s: %v", stale, err)
	}
	if err := run(dir); err != nil {
		t.Fatalf("run(%s) error = %v", dir, err)
	}
	for _, name := range []string{"README.md", "global-flags.md", "ec2.md", "tgw.md", "tgw-routes.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("run(%s) wrote no %s: %v", dir, name, err)
		}
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("run(%s) kept %s, want it removed", dir, stale)
	}
}

// TestRun_badFolder checks run reports a folder it cannot create.
func TestRun_badFolder(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}
	if err := run(filepath.Join(file, "docs")); err == nil {
		t.Errorf("run(under a file) error = nil, want an error")
	}
}

// TestCli checks the exit code and the messages of cli: 0 when it writes the pages, 1 when it cannot,
// 2 for a bad flag.
func TestCli(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatalf("writing %s: %v", file, err)
	}
	tests := []struct {
		name       string
		args       []string
		want       int
		wantStderr string
	}{
		{name: "writes", args: []string{"-out", t.TempDir()}, want: 0},
		{name: "cannot write", args: []string{"-out", filepath.Join(file, "docs")}, want: 1, wantStderr: "cmddoc: "},
		{name: "bad flag", args: []string{"-nope"}, want: 2, wantStderr: "-nope"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			if got := cli(tt.args, &stderr); got != tt.want {
				t.Errorf("cli(%q) = %d, want %d", tt.args, got, tt.want)
			}
			if !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("cli(%q) stderr = %q, want it to contain %q", tt.args, stderr.String(), tt.wantStderr)
			}
		})
	}
}
