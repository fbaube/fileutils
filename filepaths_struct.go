package fileutils

import(
)

// All "cre*" fields are R/O after creation

// Filepaths embads [Errer] and contains several paths - tipicly
// all of them are set. Its only dependency is [pay/filepath]; the 
// file system is not actually checked when creating an instance;
// mainly it does sanity checking and lexical path manipulation. 
// Item existence or non-existence is not determined here.
//
// About relative paths:
//  - They are not reliable, because... 
//  - [relToCWD] is normally session-specific
//  - [relToHome] should be too (unless single-user is guaranteed)
//  - For these reasons, the struct's [absFP] is always authoritative
//  - But they are used "In the field" within project hierarchies, so
//    they should be supported using CWDs (current working directories) 
//
// About path separators:
//  - These are sometimes hard-coded as "/", sometimes the OS sep
//    is used; the code is inconsistent 
//  - Directories should always have a slash (or OS sep) appended
//  - Symlinks should never have a slash (or OS sep) appended
//    (because we never want links to be auto-resolved) 
//
// About the input pat(s) being absolute or relative:
//  - If Absolute: Do not calculate or use relative at all
//    (altho, should relTo be used to record the CWD at creation time ?)
//  - If Relative, and relTo (a base path for the relative path) is not
//    provided, then the absolute path is calculated using the stdlib,
//    which assumes that a relative FP is relative to the CWD, which 
//    makes sense: users should be encouraged to do imports and other 
//    operations in the "most appropriate" directory, since it will
//    help resolve ambiguous situations. 
//  - MS Windows paths are not a concern here: avoid FUBAR-isms 
//
// Func's here should execute fairly quickly, because they probably 
// only need to read an inode, not any disk sectors containing content.
// 
// Input from os.Stdin will probably normally use a local file to
// capture and store the input, and such a file needs special handling. 
//
// Note that the file name (aka [FP.Base], the part of the full path 
// after the last directory separator) is not stored separately: it 
// is stored in both AbsFP and RelFP.
//
// The truth values of fields [IsExist] and [IsDir] are subject 
// to change by the actions of a caller, so the caller must be 
// careful to use and maintain the fields properly. 
// . 
type Filepaths struct {

     // ======================================
     //  KEY PATHS, which must be exported so 
     //  that they can be addressed in DB ops
     // ======================================

     // AbsFP is the authoritative field when processing individual files. 
     AbsFP string
     // RelFP is tipicly the path given on the command line - or else 
     // assumed (i.e. CWD). It is particularly useful for resolving
     // relative paths in batches of content items. The value might be
     // valid only for the current CLI invocation or user session, but 
     // is persistaed to preserve relationships among files in import batches. 
     RelFP string
     // RelTo is the dir to which RelFP is relative.
     RelTo string

     // =====================
     //  SNAPSHOT of ARGS at 
     //    STRUCT CREATION 
     // =====================

     // creIsAbs describes field [creFP]
     //  - if true, this struct was created using an abs.FP, not a rel.FP,
     //    and [relFP] should be empty, and [relTo] can record the CWD 
     //  - if false, relFP is as passed in, and if relTo argument was "",
     //    CWD applied and it is saved, and used to calculate [absFP] 
     creIsAbs bool // formerly GotAbs 
     // creFP is the path used to instantiate; can be either abs or rel. 
     creFP string
     // creRelTo is the dir to which creFP is relative (if it is relative),
     // and will tipicly record the CWD at instantiation. 
     creRelTo string

     // =================
     //  SUPPORTING DATA
     // =================

     // Errer helps sometimes. 
     Errer
     // Local (from func [path/filepath/IsLocal]) means OK; 
     // not-Local might flag the possibility of a security hole.
     // This does in practice appear to have many false negatives.
     isLocal bool
     // Valid (from func [path/filepath/ValidPath]) fails for 
     // absolute paths, but can be set to `true` for them. 
     isValid bool
     // dispRelToHome ie for display to the user. It should be useful
     // any any point in a session, and in the CLI should be simple
     // to compare to CWD. It should not be persisted. 
     dispRelToHome string
}

