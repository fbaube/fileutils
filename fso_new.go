package fileutils

import (
	"io/fs"
	"os"
	"fmt"
    "uuid"
	"errors"
	"syscall"
    FP "path/filepath"
    SU "github.com/fbaube/stringutils"
)

// NewFSObject takes an absolute filepath; if the
// argument is relative, the CWD will be used. 
func NewFSObject(anAbsFP string) *FSObject {
     if anAbsFP == "" { return nil } 
     if FP.IsAbs(anAbsFP) {
        return newFSObject(anAbsFP, "", "", nil)
      } else {
        cwd, _ := os.Getwd()
        return newFSObject("", anAbsFP, cwd, nil) } 
     }

// NewFSObjectRelative takes a relative path plus
// what it's relative to (which defaults to the CWD).
func NewFSObjectRelative(aRelFP, aRelTo string) *FSObject {
     if aRelFP == "" { return nil }
     if aRelTo == "" { cwd, _ := os.Getwd(); aRelTo = cwd }
     var pFSO = new(FSObject) 
     if FP.IsAbs(aRelFP) || !FP.IsAbs(aRelTo) {
        pFSO.SetError(fmt.Errorf(
            "newfso: bad path in rel<%s> or aRelTo<%s>", aRelFP, aRelTo))
        return pFSO 
     }
     return newFSObject("", aRelFP, aRelTo, nil) 
     }

// NewFSObjectRooted takes a relative path 
// and a sandboxed local filesystem Root.
func NewFSObjectRooted(aRelFP string, pR *os.Root) *FSObject {
     if aRelFP == "" { return nil }
     if pR == nil { panic("fsonew: nil Root") }
     var pFSO = new(FSObject) 
     var nm = pR.Name()
     if FP.IsAbs(aRelFP) {
        pFSO.SetError(fmt.Errorf(
            "newfso: bad relpath<%s> for root<%s>", aRelFP, nm))
        return pFSO
        }
     return newFSObject("", aRelFP, "", pR) 
     }

// NewFSObject (taking a simple filepath) and its two variations
// (taking a filepath relative to a directory or an [os.Root])
// take some combination of absolute filepath, relative filepath,
// and Root, and analyze the object at the path (if it exists).
// They do not load and analyse content. If the item at the path
// is a symlink, they analyze the link itself (using Lstat) and
// not its terget (using Stat).
//
// If a relative path is provided without a corresponding 
// Root or directory, it is appended to the CWD. Using the 
// CWD may not be the desired behavior, in which case, use 
// [NewFSObjectRelativeTo]. 
//
// # Return value
// 
// There is only one return value, a pointer, always non-nil
// (unless calling arguments are groosly incorrect). If there
// is an error to be returned, it is in the embedded struct
// [Errer], and the rest of the returned struct is empty and
// invalid, except (maybe!) the embedded struct [Filepaths]. 
//
// To create a memmory-only FSObject (with content not drawn
// from disk), create ("by hand") a new pathless FSObject from 
// the content. Another way would be to create a temp file.
// But do not pass in a zero-length file path. 
//
// When Root is nil, the security of this func is not known.
// However, as stated above, this func does not automatically
// follow a symlink: it analyzes the symbolic link itself. 
//
// # When a Root is provided (i.e. not nil) 
// 
// Methods on os.Root will follow symlinks, but a symlink
// may not reference a location outside the root, and a
// symlink must be a relative path, not ever an absolute.
//
// Methods on Root allow traversal of filesystem boundaries,
// Linux bind mounts, /proc special files, and access to
// Unix device files.
//
// func (r *Root) Name() string
//
// Name returns the name of the directory presented to OpenRoot.
// It is safe to call Name after [Close].
// 
// func os.OpenInRoot(dir, name string) (*File, error)
//
// This opens the file name in the directory dir. It is
// equal to OpenRoot(dir) followed by opening the file in
// the root. OpenInRoot returns an error if any component
// of the name references a location outside of dir.
//
// func OpenRoot(name string) (*Root, error)
//
// OpenRoot opens the named directory. It follows symbolic
// links in the directory name. If there is an error, it
// will be of type *PathError.
// .
func newFSObject(absFP, relFP, relTo string, pR *os.Root) *FSObject {
     var pFPs *Filepaths 
     var pFSO *FSObject

     var analyzee string
     pFSO = new(FSObject) 
     
     // Root has its own API, with special handling,
     // and it should be the default because it is
     // more secure, so let's handle it first. Only
     // the relative filepath argument should be set. 
     if pR != nil {
        if absFP != "" || relFP == "" || relTo != "" {
           pFSO.SetError(errors.New("fsonew: bad argument with os.Root"))
           return pFSO
           }
        analyzee = FP.Join(R.Name(), relFP)
        pFPs = NewFilepathsFromRel(relFP, relTo) 
      } else if absFP != "" { 
        analyzee = absFP
        pFPs = NewFilepathsFromAbs(absFP)
      } else if relFP != "" {
     // if relTo == "" { relTo, _ = os.Getwd() } // NewFilepaths can handle 
        analyzee = FP.Join(relTo, relFP)
        pFPs = NewFilepathsFromRel(relFP, relTo) 
      } else { // Weird ERROR
        fmt.Fprintf(os.Stderr, "newfsobject: failure on: " +
             "abs<%s> rel<%s> relTo<%s> root <%p> \n",
             absFP, relFP, relTo, pR)
      }
      var pPE = new(os.PathError)
      pPE.Op = "newfsobject"
      pPE.Path = analyzee 
      if pFPs.HasError() {
         pPE.Err = errors.New("bad path")
         pFSO.SetError(pPE)
         pFSO.Filepaths = *pFPs 
         return pFSO 
         }
         
     // We do not want to accidentally follow symlinks.
     // If the path is a directory and needs a trailing
     // slash (or OS sep), it will be added later.
     pFPs.TrimPathSepSuffixes()
     // func PathInfo(path string) (os.FileInfo, Flags, error)
     pFI, flags, e := PathInfo(analyzee) 
     // FIRST check for error and existence
     fmt.Fprintf(os.Stderr,
        "fsonew: FP<%s> Rel?<%s> Exist?<%s> err<%s> Local?<%s> Valid?<%s> \n",
         analyzee, SU.Yn(!pFPs.creIsAbs), SU.Yn(flags.isExist), 
         pFPs.Error(), SU.Yn(pFPs.isLocal), SU.Yn(pFPs.isValid))
	if e != nil {
         pPE.Err = e 
         pFSO.SetError(pPE)
         pFSO.Filepaths = *pFPs 
         return pFSO 
	     }
	if pFPs.HasError() {
         pPE.Err = pFPs.GetError()
         pFSO.SetError(pPE)
         pFSO.Filepaths = *pFPs 
         return pFSO 
	     }

    // =======================================================
	//  Now we have a valid FileInfo and PathInfo. From here 
    //  onward we can return a valid FSObject rather than var 
    //  Empty. This is also where we can assign a UUID.
    // =======================================================
	pFSO.Filepaths = *pFPs
	pFSO.finfo = pFI
    // Do not set the TableName tho 
    pFSO.u = uuid.NewV7()
	// pFSO.Exists = true
	// Also set the time of access
	// pFSO.LastCheckTime = time.Now()

	// (Now we can) Check for a directory, and if
	// it is, add the trailing slashes back in.
	if pFI.IsDir() {
	   pFSO.Filepaths.EnsurePathSepSuffixes()
	   }
    // ----------------------------------------------
    // If it's a symlink, (for now) issue a big note.
    if pFSO.fsoType == FSO_type_SYML {
    // func (r *Root) os.Readlink(name string) (string, error)
       slS, slE := os.Readlink(pFSO.Filepaths.AbsFP)
       fmt.Fprintf(os.Stderr, "SYMLINK: src|%s| tgt|%s| err|%s| \n",
        pFSO.Filepaths.AbsFP, slS, slE)
    }
    // -----------------------------------------------
	// Now we try to fetch the fields that might be OS-dependent
	s, ok := pFI.Sys().(*syscall.Stat_t)
        if !ok {
	       // Non-fatal error
	       // FIXME: This might be difficult to debug 
	       pe := &fs.PathError{ Op:"fs.fileinfo.sys", 
	       	      Path:pFSO.Filepaths.AbsFP, Err:errors.New(
		     "cannot convert Stat.Sys() to syscall.Stat_t " +
		     "(should NOT be fatal!)") }
		pFSO.SetError(pe)
		// Do not return, from here 
	       }
        var nlinks int
        nlinks = int(s.Nlink)
        if nlinks > 1 && (pFI.Mode()&fs.ModeSymlink == 0) {
                // The index number of this file's inode:
                pFSO.inode   = int(s.Ino)
                pFSO.nrLinks = int(s.Nlink)
        }
        // TODO: FILE PERMS
        // inode, nlinks int64

	    pFSO.perms = permString(pFI)
	
        return pFSO 
}

// ==================

// TODO: Maybe generalize it to have the funcs MustNoContent & MustBeLeaf 

/* REF: ifc fs.FileInfo
Name() string       // base name of the item
Size() int64        // length in bytes for regular files; else TBS
Mode() FileMode     // file mode bits
ModTime() time.Time // modification time
IsDir() bool        // abbreviation for Mode().IsDir()
Sys()   any

REF: ifc fs.DirEntry
Name() string // base name of the item
IsDir() bool
// Type returns a subset of the usual FileMode bits returned by [FileMode.Type] 
Type() FileMode
// Info may be from the time of either (a) the original directory read, 
// or (b) the call to Info. If the file has been removed or renamed since 
// the directory read, Info may return an error satisfying  errors.Is(err,
// ErrNotExist). If the entry denotes a symlink, Info reports information
// about the link itself, like [Lstat] does, and not the symlink's target.
Info() (FileInfo, error)
*/

/*
TODO
Change this to FSO
Make it a func that uses the FileInfo
Delete the field from the struct
*/

// FSObjectType examines the embedded [os.FileInfo] 
// to return a value in the set of FSO_type_* 
func (p *FSObject) FSObjectType() FSO_type {
     if p.isFile    { return FSO_type_FILE } 
     if p.isDir     { return FSO_type_DIRR } 
     if p.isSymlink { return FSO_type_SYML } 
     return FSO_type_OTHR 
}

