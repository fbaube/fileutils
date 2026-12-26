package fileutils

import(
	"fmt"
	"os"
	"io/fs"
	"errors"
	S "strings"
	FP "path/filepath"
	SU "github.com/fbaube/stringutils"
)

func init() {
     var s string
     var bAr, bVr, bLr, bAa, bVa, bLa bool 
     // Let's test "." (a rel)
     s = "."
     bAr = FP.IsAbs(s)
     bVr = fs.ValidPath(s)
     bLr = FP.IsLocal(s)
     // Let's test "/" (an abs) 
     s = "/"
     bAa = FP.IsAbs(s)
     bVa = fs.ValidPath(s)
     bLa = FP.IsLocal(s)
     fmt.Printf("abs/valid/local <.> %s%s%s </> %s%s%s \n",
         SU.Yn(bAr), SU.Yn(bVr), SU.Yn(bLr), SU.Yn(bAa), SU.Yn(bVa), SU.Yn(bLa))
     }

// NewFilepathsFromAbs takes an absolute filesystem path. In this
// case, relative FP info is not reliable or needed, but the CWD
// is recorded in relTo (altho not until the call to newFilepaths).
//
// This func relies as much as possible on stdlib. It does not 
// accept an empty filepath, but "." is accepted and means the CWD. 
//
// NOTE: stdlib funcs called here ([fs.Valid], fs.IsLocal]) reject
// absolute filepaths.
//
// Ref: type PathError struct {	Op string; Path string; Err error }
// .
func NewFilepathsFromAbs(anAbsFP string) *Filepaths {

     if anAbsFP == ""  { return nil }
     if anAbsFP == "." { anAbsFP, _ = os.Getwd() }
     pFPs := new(Filepaths)
     var e error
     if e = checkPaths(anAbsFP, "", ""); e != nil {
        pFPs.SetError(e)
        return pFPs
        }
     anAbsFP, _, _ = cleanPaths(anAbsFP, "", "")
     
     return newFilepaths(anAbsFP, "", "")
     }

// NewFilepathsFromRel takes a relative filesystem path ("relFP") 
// and optional relative-to absolute filepath ("relTo"). If relTo
// is empty (i.e. "") then CWD is assumed. "." is valid for the 
// second argument but not the first. In any case, an absolute 
// FP is calculated and recorded in absFP (altho not until the
// call to newFilepaths).
//
// Ref: type PathError struct {	Op string; Path string; Err error }
// .
func NewFilepathsFromRel(aRelFP, aRelTo string) *Filepaths {

     // aRelTo can be empty but aRelFP cannot 
     if aRelFP == "" { return nil }
     if aRelTo == "" { aRelTo, _ = os.Getwd() }
     
     pFPs := new(Filepaths)
     var e error
     if e = checkPaths("", aRelFP, aRelTo); e != nil {
        pFPs.SetError(e)
        return pFPs
     }
     _, aRelFP, aRelTo = cleanPaths("", aRelFP, aRelTo)
     
     return newFilepaths("", aRelFP, aRelTo)
     }

// When newFilepaths is called, arguments have been sanity-checked
// and cleaned up, and either
//  - the 1st argument is the only argument not "", or else
//  - it is "" and the 2nd and 3rd arguments are not 
// .
func newFilepaths(anAbs, aRel, aRelTo string) *Filepaths {

     // We do not want to accidentally follow symlinks, so we trim
     // off a trailling slash now; we can add it back later if it
     // is a directory (but not if it is a symlnk).
     // pFPs.TrimPathSepSuffixes()
     
     // ---------------------------
     //  Basic checks using stdlib
     //   (not well-bahaved for abs.paths)
     // ---------------------------
     pFPs := new(Filepaths) 
     var absToCheck string 
     if anAbs != "" {
        pFPs.creIsAbs = true
        absToCheck = anAbs
      } else {
        pFPs.creIsAbs = false
        absToCheck = FP.Join(aRel, aRelTo)
      }
     // Validate it (altho we expect this 
     // call to fail if it is an absolute FP) 
     pFPs.isValid = fs.ValidPath(absToCheck)
     // Check whether it is local.
     pFPs.isLocal = FP.IsLocal(absToCheck)

     // "It's an absolute path" and "It is a valid path"
     // should be mutually exclusive. I think. 
     if pFPs.creIsAbs && pFPs.isValid {
        println("Abs isValid() ?!:", absToCheck) 
	    }
     if pFPs.creIsAbs && pFPs.isLocal {
        println("Abs isLocal() ?!:", absToCheck) 
	    }
     pPE := &fs.PathError{ Op:"newfps", Path: absToCheck }
     
     if !(pFPs.isValid || pFPs.creIsAbs) {
        pPE.Err = fs.ErrInvalid
	    pFPs.SetError(pPE)
	    return pFPs
	    }
        
     // Maybe required somewhere near here for Windoze:
     // func Localize(path string) (string, error)
     // Localize converts a slash-separated path into an OS path.
     // The input path must be a valid path per io/fs.ValidPath.
     // Localize returns an error if the path cannot be represented
     // by the OS. For example, the path a\b is rejected on Windows,
     // cos \ is a separator character and cannot be part of a filename.

     	pFPs.absFP = absToCheck
     // If got an abs.FP 
     if pFPs.creIsAbs {
	    pFPs.relTo, _ = os.Getwd()
        pFPs.dispRelToHome = Enhomed(absToCheck) 
      } else {
        if aRelTo == "" {
           pFPs.absFP, _ = FP.Abs(aRel) // need not be PathError
         } else {
           pFPs.absFP = FP.Join(aRelTo, aRel)
         }
      }
      pFPs.dispRelToHome = Enhomed(absToCheck)
      return pFPs 
}

// checkPaths returns a *fs.PathError (or nil).
func checkPaths(abs, rel, relTo string) error {
     if abs != "" && !FP.IsAbs(abs) { 
        return newCheckPathsError("fpsnew: path not absolute", abs) } 
     if rel != "" && FP.IsAbs(rel) { 
        return newCheckPathsError("fpsnew: path not relative", rel) }
     if relTo != "" && !FP.IsAbs(relTo) { 
        return newCheckPathsError("fpsnew: relative-to base path not absolute", relTo) }
     return nil 
}

func newCheckPathsError(msg, path string) error {
     return &fs.PathError { Op: msg, Path: path }
     }

func cleanPaths(abs, rel, relTo string) (A, R, R2 string) {
      A = FP.Clean(abs)
      R = FP.Clean(rel)
      R2= FP.Clean(relTo)
      return A, R, R2 
}
