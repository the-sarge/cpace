package cpace

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type fuzzTargetRegistryEntry struct {
	Target  string `json:"target"`
	Package string `json:"package"`
	Binary  string `json:"binary"`
}

type ossFuzzBuildTarget struct {
	Module string
	Target string
	Binary string
	Line   string
}

var fuzzTargetBinaryPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

func TestFuzzTargetRegistrySchema(t *testing.T) {
	entries := readFuzzTargetRegistry(t)
	seenTargets := make(map[string]struct{}, len(entries))
	seenBinaries := make(map[string]struct{}, len(entries))

	for i, entry := range entries {
		if entry.Target == "" {
			t.Errorf("entry %d has empty target", i)
		}
		if entry.Package != "." {
			t.Errorf("entry %d target %q package got %q want .", i, entry.Target, entry.Package)
		}
		if entry.Binary == "" {
			t.Errorf("entry %d target %q has empty binary", i, entry.Target)
		} else if !fuzzTargetBinaryPattern.MatchString(entry.Binary) {
			t.Errorf("entry %d target %q binary got %q want match %s", i, entry.Target, entry.Binary, fuzzTargetBinaryPattern)
		}

		if _, ok := seenTargets[entry.Target]; ok {
			t.Errorf("duplicate target %q", entry.Target)
		}
		seenTargets[entry.Target] = struct{}{}

		if _, ok := seenBinaries[entry.Binary]; ok {
			t.Errorf("duplicate binary %q", entry.Binary)
		}
		seenBinaries[entry.Binary] = struct{}{}
	}
}

func TestFuzzTargetRegistryMatchesDefinedTargets(t *testing.T) {
	entries := readFuzzTargetRegistry(t)
	want := make([]string, 0, len(entries))
	for _, entry := range entries {
		want = append(want, entry.Target)
	}

	// Ask the compiled test binary which fuzz targets Go registered.
	// List mode exits before running tests, including this one.
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), binary, "-test.list=^Fuzz") // #nosec G204,G702 -- Runs this test binary with a fixed list filter.
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("list fuzz targets: %v", err)
	}
	got := strings.Fields(string(out))
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("runnable fuzz targets got %v want %v", got, want)
	}
}

func TestFuzzTargetRegistryMatchesOSSFuzzBuild(t *testing.T) {
	entries := readFuzzTargetRegistry(t)
	buildTargets := readOSSFuzzBuildTargets(t)
	if len(buildTargets) == 0 {
		t.Fatal("ossfuzz/build.sh has no compile_native_go_fuzzer lines")
	}

	module := readModulePath(t)
	for i, target := range buildTargets {
		if target.Module != module {
			t.Errorf("ossfuzz/build.sh compile line %d module got %q want %q", i, target.Module, module)
		}
	}

	wantLines := make([]string, 0, len(entries))
	for _, entry := range entries {
		wantLines = append(wantLines, fmt.Sprintf("compile_native_go_fuzzer %s %s %s", module, entry.Target, entry.Binary))
	}

	gotLines := make([]string, 0, len(buildTargets))
	for _, target := range buildTargets {
		gotLines = append(gotLines, target.Line)
	}

	if !reflect.DeepEqual(gotLines, wantLines) {
		t.Fatalf("ossfuzz/build.sh compile lines got\n%s\nwant\n%s", strings.Join(gotLines, "\n"), strings.Join(wantLines, "\n"))
	}
}

func readFuzzTargetRegistry(tb testing.TB) []fuzzTargetRegistryEntry {
	tb.Helper()

	data, err := os.ReadFile(".github/fuzz-targets.json")
	if err != nil {
		tb.Fatalf("read .github/fuzz-targets.json: %v", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var entries []fuzzTargetRegistryEntry
	if err := decoder.Decode(&entries); err != nil {
		tb.Fatalf("parse .github/fuzz-targets.json: %v", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		if err == nil {
			tb.Fatal(".github/fuzz-targets.json contains multiple JSON values")
		}
		tb.Fatalf("parse trailing data in .github/fuzz-targets.json: %v", err)
	}
	if len(entries) == 0 {
		tb.Fatal(".github/fuzz-targets.json contains no targets")
	}

	return entries
}

func readOSSFuzzBuildTargets(tb testing.TB) []ossFuzzBuildTarget {
	tb.Helper()

	data, err := os.ReadFile("ossfuzz/build.sh")
	if err != nil {
		tb.Fatalf("read ossfuzz/build.sh: %v", err)
	}

	var targets []ossFuzzBuildTarget
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "compile_native_go_fuzzer ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 4 {
			tb.Fatalf("ossfuzz/build.sh compile line %q field count got %d want 4", line, len(fields))
		}
		targets = append(targets, ossFuzzBuildTarget{
			Module: fields[1],
			Target: fields[2],
			Binary: fields[3],
			Line:   line,
		})
	}
	if err := scanner.Err(); err != nil {
		tb.Fatalf("scan ossfuzz/build.sh: %v", err)
	}

	return targets
}

func readModulePath(tb testing.TB) string {
	tb.Helper()

	data, err := os.ReadFile("go.mod")
	if err != nil {
		tb.Fatalf("read go.mod: %v", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 2 && fields[0] == "module" {
			return fields[1]
		}
	}
	if err := scanner.Err(); err != nil {
		tb.Fatalf("scan go.mod: %v", err)
	}
	tb.Fatal("go.mod has no module line")
	return ""
}
