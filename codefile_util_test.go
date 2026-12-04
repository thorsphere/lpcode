// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package lpcode_test

// Import packages
import (
	"os"      // Import os to write and read test fixtures.
	"testing" // Import testing for test helpers.

	"github.com/thorsphere/lpcode" // Import lpcode for the public Codefile API.
	"github.com/thorsphere/tsfio"  // Import tsfio for typed paths.
)

// newTestCodefile returns a Codefile whose output is in a clean temporary directory.
func newTestCodefile(t *testing.T, name tsfio.Filename) *lpcode.Codefile {
	// Attribute failures to the caller.
	t.Helper()
	// Use a directory that is removed even if the test fails.
	cf, err := lpcode.NewCodefile(tsfio.Directory(t.TempDir()), name)
	// Stop if the output path could not be prepared.
	if err != nil {
		t.Fatal(err)
	}
	// Return the initialized Codefile.
	return cf
}

// writeCodefileFixture writes contents to path or stops the test.
func writeCodefileFixture(t *testing.T, path, contents string) {
	// Attribute failures to the caller.
	t.Helper()
	// Write the fixture independently of the library under test.
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

// assertCodefileContents checks that the output exists and matches want byte for byte.
func assertCodefileContents(t *testing.T, cf *lpcode.Codefile, want string) {
	// Attribute failures to the caller.
	t.Helper()
	// Read directly so a missing file cannot pass an empty-content check.
	got, err := os.ReadFile(string(cf.Filepath()))
	// Stop if the output could not be read.
	if err != nil {
		t.Fatal(err)
	}
	// Compare raw contents rather than normalizing whitespace.
	if string(got) != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}
