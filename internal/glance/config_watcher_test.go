package glance

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Many editors save a file by replacing it with a new one, which stops it from being watched
func TestConfigFilesWatcherReloadsAfterIncludeError(t *testing.T) {
	writeFile := func(t *testing.T, path, contents string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	rename := func(t *testing.T, from, to string) {
		t.Helper()
		if err := os.Rename(from, to); err != nil {
			t.Fatal(err)
		}
	}

	saveMethods := map[string]func(t *testing.T, path, contents string){
		"old file renamed": func(t *testing.T, path, contents string) {
			rename(t, path, path+"~")
			writeFile(t, path, contents)
		},
		"old file overwritten by rename": func(t *testing.T, path, contents string) {
			writeFile(t, path+".tmp", contents)
			rename(t, path+".tmp", path)
		},
	}

	for method, save := range saveMethods {
		for _, savedFile := range []string{"glance.yml", "home.yml"} {
			t.Run(savedFile+"/"+method, func(t *testing.T) {
				t.Parallel()

				dir := t.TempDir()
				mainFile := filepath.Join(dir, "glance.yml")
				writeFile(t, mainFile, "$include: home.yml\n")
				writeFile(t, filepath.Join(dir, "home.yml"), "initial\n")

				contents, includes, err := parseYAMLIncludes(mainFile)
				if err != nil {
					t.Fatal(err)
				}

				changes := make(chan string, 10)
				errs := make(chan error, 10)

				stop, err := configFilesWatcher(
					mainFile, contents, includes,
					func(newContents []byte) { changes <- string(newContents) },
					func(err error) { errs <- err },
				)
				if err != nil {
					t.Fatal(err)
				}
				defer stop()
				<-changes // called once with the initial contents

				save(t, filepath.Join(dir, savedFile), "$include: missing.yml\n")

				select {
				case <-errs:
				case <-time.After(5 * time.Second):
					t.Fatal("expected an error about the missing include")
				}

				save(t, filepath.Join(dir, savedFile), "fixed\n")

				select {
				case got := <-changes:
					if strings.TrimSpace(got) != "fixed" {
						t.Errorf("got contents %q, want %q", got, "fixed")
					}
				case <-time.After(5 * time.Second):
					t.Error("config was not reloaded after fixing the include")
				}
			})
		}
	}
}
