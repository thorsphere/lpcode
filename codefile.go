// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package lpcode provides tools for generating Go source text.
//
// [Code] is a fluent builder for Go source fragments. Its zero value is ready
// to use. [Code.String] returns the raw text, and [Code.Format] formats it in
// place. [TestVar] describes test variables for declaration generation.
//
// [Codefile] writes generated source to disk. Use [NewCodefile] to prepare the
// output path, then call [Codefile.StartFile] to create or truncate the file and
// append its header, [Codefile.WriteCode] to append raw source, and
// [Codefile.FinishFile] to append the footer and format the result.
//
// The .header and .footer templates are required. For each suffix, lookup
// first appends it to the output path. If that path is absent, lookup appends
// the suffix to the original filename, resolving relative paths against the
// working directory. Generation is not transactional: a failed step can leave
// the output changed.
//
// Formatting uses go/format. It can detect syntax errors but does not
// type-check or compile the generated source.
package lpcode

// Import packages
import (
	"fmt"       // Import fmt to describe paths in errors.
	"go/format" // Import format to format Go source.

	"github.com/thorsphere/tserr" // Import tserr for structured errors.
	"github.com/thorsphere/tsfio" // Import tsfio for path validation and file operations.
)

// Codefile manages a generated Go source file. Use NewCodefile to initialize it,
// then call StartFile, WriteCode, and FinishFile. Generation is not transactional.
type Codefile struct {
	fn tsfio.Filename // The original filename used for template fallback.
	fp tsfio.Filename // The joined output path.
}

// The template suffixes identify the required header and footer files.
const (
	headerSuffix = ".header" // The suffix for the template prepended to the source.
	footerSuffix = ".footer" // The suffix for the template appended to the source.
)

// NewCodefile returns a Codefile for the validated path formed by joining dn and
// fn. It does not create the output file or check directory containment.
func NewCodefile(dn tsfio.Directory, fn tsfio.Filename) (*Codefile, error) {
	// Create the file path by joining the directory name and filename using tsfio.Path.
	f, err := tsfio.Path(dn, fn)
	// Return nil and an error if the file path cannot be created.
	if err != nil {
		return nil, tserr.Op(&tserr.OpArgs{Op: "Path", Fn: fmt.Sprintf("%q + %q", dn, fn), Err: err})
	}
	// Keep both paths for output and template lookup.
	return &Codefile{fp: f, fn: fn}, nil
}

// Filepath returns the file path of the Codefile. It returns an empty string
// if the Codefile is nil.
func (cf *Codefile) Filepath() tsfio.Filename {
	// Return an empty string if the Codefile is nil.
	if cf == nil {
		return ""
	}
	// Return the file path of the Codefile.
	return cf.fp
}

// StartFile creates or truncates the output, then appends the required header.
// It tries the output path plus .header first, then the original filename plus
// .header if the first path is absent. A missing header leaves the output empty.
func (cf *Codefile) StartFile() error {
	// Return an error if the Codefile is nil.
	if cf == nil {
		return tserr.NilPtr()
	}
	// Reset the file using tsfio.ResetFile. If an error occurs, return an error.
	if e := tsfio.ResetFile(cf.fp); e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "ResetFile", Fn: string(cf.fp), Err: e})
	}

	// Append the header only after the reset succeeds.
	return cf.appendTemplate(headerSuffix)
}

// WriteCode appends the raw source of c to the output, creating the file if
// needed. It returns an error if c or cf is nil or the write fails.
func (cf *Codefile) WriteCode(c *Code) error {
	// Return an error if the Codefile is nil.
	if cf == nil {
		return tserr.NilPtr()
	}
	// Return an error if the Code is nil.
	if c == nil {
		return tserr.NilPtr()
	}
	// Write the source code of c to the code file using tsfio.WriteStr.
	// If an error occurs, return the error of WriteStr.
	return tsfio.WriteStr(cf.fp, c.String())
}

// FinishFile appends the required footer and formats the output. It tries the
// output path plus .footer first, then the original filename plus .footer if
// the first path is absent. A parse error leaves the footer appended.
func (cf *Codefile) FinishFile() error {
	// Return an error if the Codefile is nil.
	if cf == nil {
		return tserr.NilPtr()
	}

	// Format only if the footer was appended successfully.
	if err := cf.appendTemplate(footerSuffix); err != nil {
		return err
	}
	// Format the code file.
	if e := cf.Format(); e != nil {
		// If an error occurs, return an error.
		return tserr.Op(&tserr.OpArgs{Op: "format", Fn: string(cf.fp), Err: e})
	}
	// Return nil if the file is finished successfully.
	return nil
}

// appendTemplate appends the required template identified by suffix for an
// initialized Codefile, without retrying with a fallback on an append error.
func (cf *Codefile) appendTemplate(suffix tsfio.Filename) error {
	// Resolve the template before appending it.
	fn, err := cf.findTemplate(suffix)
	// Return the lookup error without appending anything.
	if err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "findTemplate", Fn: string(cf.fn + suffix), Err: err})
	}
	// Append the selected template and report failures against the destination.
	if err := tsfio.AppendFile(&tsfio.Append{FileA: cf.fp, FileI: fn}); err != nil {
		return tserr.Op(&tserr.OpArgs{Op: "AppendFile", Fn: string(cf.fp), Err: err})
	}
	// Report success after the append completes.
	return nil
}

// findTemplate returns the first existing path for suffix on an initialized
// Codefile, checking the output-side path before the original filename.
func (cf *Codefile) findTemplate(suffix tsfio.Filename) (tsfio.Filename, error) {
	// Try the original filename only if the output-side path is absent.
	for _, fn := range [...]tsfio.Filename{cf.fp + suffix, cf.fn + suffix} {
		// Check whether this candidate is present.
		exists, err := tsfio.ExistsFile(fn)
		// A lookup failure is not evidence that the template is absent.
		if err != nil {
			return "", tserr.Op(&tserr.OpArgs{Op: "ExistsFile", Fn: string(fn), Err: err})
		}
		// Select the first present candidate; AppendFile validates its type.
		if exists {
			return fn, nil
		}
	}
	// Report both candidate paths when neither exists.
	return "", tserr.NotExistent(fmt.Sprintf("%s or %s", cf.fn+suffix, cf.fp+suffix))
}

// String returns the contents of the code file as a string. It returns an empty string
// if the Codefile is nil or if any error occurs during reading the file.
func (cf *Codefile) String() string {
	// Return an empty string if the Codefile is nil.
	if cf == nil {
		return ""
	}

	// Read the contents of the code file using tsfio.ReadFile.
	i, e := tsfio.ReadFile(cf.fp)

	// Return an empty string if the read fails.
	if e != nil {
		return ""
	}

	// Return the contents of the code file as a string.
	return string(i)
}

// Format rewrites the output using go/format. A parse error leaves the output
// unchanged; a write error may leave it truncated or partially written.
func (cf *Codefile) Format() error {
	// Return an error if the Codefile is nil.
	if cf == nil {
		return tserr.NilPtr()
	}
	// Read the contents of the code file using tsfio.ReadFile.
	i, e := tsfio.ReadFile(cf.fp)
	// If an error occurs, return the error.
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "ReadFile", Fn: string(cf.fp), Err: e})
	}
	// Format the contents of the code file using format.Source.
	o, e := format.Source(i)
	// If an error occurs, return the error.
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "Source", Fn: string(cf.fp), Err: e})
	}
	// Write the formatted contents back to the code file using tsfio.WriteSingleStr.
	if e := tsfio.WriteSingleStr(cf.fp, string(o)); e != nil {
		// If an error occurs, return the error.
		return tserr.Op(&tserr.OpArgs{Op: "WriteSingleStr", Fn: string(cf.fp), Err: e})
	}
	// Return nil if the code file is formatted successfully.
	return nil
}
