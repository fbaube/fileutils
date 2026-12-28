package fileutils

import(
	"fmt"
)

// Path validity and path locality are very closely related.

// Notes about ValidPath, from https://pkg.go.dev/io/fs#ValidPath:
//  - func ValidPath(name string) bool
//  - It says whether the given path name is valid for use in a call to Open.
//  - Path names passed to open are UTF-8-encoded, UNROOTED (i.e. relative), 
//    slash-separated sequences of path elements, like “x/y/z”.
//  - Path names must not contain an element that is “.” or “..” or the empty
//    string, except for the special case that the name "." may be used for
//    the [local] root directory. (Maybe use func path.Clean(path string) ?)
//  - Paths must not start or end with a slash: “/x” and “x/” are invalid.
//    (Note that the latter conflicts with our app's internal rules.) 
//  - Note that paths are slash-separated on all systems, even Windows.
//    Paths containing other characters such as backslash and colon are
//    accepted as valid, but those characters must never be interpreted
//    by an FS implementation as path element separators.

// Notes about Local (the concept is like [os.Root]), 
// from https://go.dev/blog/osroot and Go API docs:
//  - Func path/filepath.IsLocal reports whether a path is “local”,
//    i.e. one which:
//  - * Does not escape the directory in which it is evaluated
//      ("../etc/passwd" is not allowed), i.e. it is within the
//      subtree rooted at the directory in which path is evaluated
//  - * Is not an absolute path ("/etc/passwd" is not allowed);
//  - * Is not empty ("" is not allowed);
//  - * On Windows, is not a reserved name (“COM1” is not allowed).
//  - It use lexical processing only, i.e. it does not account for
//    the effect of any symbolic links in the filesystem.
//  - If IsLocal(path) returns true, then
//  - * FP.Join(base, path) is always a path contained within base, and
//  - * FP.Clean(path) is always an unrooted path with no ".." path elements.
//  - Func path/filepath.Localize converts a /-separated path into
//    a local operating system path; the input path must be a valid
//    path as reported by io/fs.ValidPath; it returns an error if
//    the path cannot be represented by the operating system.
//  - A program may defend against unintended symlink traversal 
//    by using func path/filepath.EvalSymlinks to resolve links in
//    untrusted names before validation, but this two-step process
//    is vulnerable to TOCTOU races.
//  - Func path/filepath.EvalSymlinks returns the path name after
//    evaluating of any symbolic links; if path is relative, the
//    result will be relative to the current directory, unlessc one
//    of the components is an absolute symbolic link; EvalSymlinks
//    calls Clean on the result.
//  - A program that takes potentially attacker-controlled paths
//    should almost always use filepath.IsLocal or filepath.Localize
//    to validate or sanitize those paths.
//  - os.Root ensures that symbolic links pointing outside the root
//    directory cannot be followed, providing additional security.

func (p *Filepaths) String() string {
    var src = "rel"
	if p.creIsAbs { src = "abs" }
	return fmt.Sprintf("FPs(C:%s:R:%s:A:%s", src, p.RelFP, p.AbsFP)
}

