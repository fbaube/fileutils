package fileutils

import (
	"fmt"
	"errors"
	"io"
	"os"
	"io/fs"
    "uuid"
	"crypto/md5"
	CT "github.com/fbaube/ctoken"
	SU "github.com/fbaube/stringutils"
	L "github.com/fbaube/mlog"
)

// Flags collects filesystem flags that can be deduced from 
// an [os.FileInfo] (and also from the error that a call to
// get the FileInfo might return).
// 
// The handling of item non-existence requires explanation. 
// In the stdlib, non-existence is indicated (by a call to
// [fs.Stat] or [fs.Lstat]) by an error return that is
// [fs.ErrNotExist]. But here, this error is indicated by
// leaving Flags.isExist false (and therefore also method
// [FileInfo.IsExist]), and no error value is returned.
// When this happens, a user of this struct should
//  - set a field [Errer] to a [*PathError]
//  - not rely on any other flags in this struct - they are invalid
//
// The zero value of this struct is: the item does not exist.
// .
type Flags struct { 
     isExist bool // stupid name, but IAW stdlib convention 
     isDir   bool
     isFile  bool
     isSymlink bool
     isDirlike bool // dir or symlink: a non-leaf, functionally 
	 fsoType FSO_type
}

func (f Flags) IsExist() bool { return f.isExist }
func (f Flags) IsDir()   bool { return f.isDir  }
func (f Flags) IsFile()  bool { return f.isFile }
func (f Flags) IsSymlink() bool { return f.isSymlink }
func (f Flags) IsDirlike() bool { return f.isDirlike }
func (f Flags) FSOtype() FSO_type { return f.fsoType }

// PathInfo sets flags for the path by callng [os.Lstat] 
// to get a [os.FileInfo], which is an interface, not a 
// struct. When no item exists at the path, the stdlib 
// error [fs.ErrNotExist] is consumed and in its place,
// Flags.isExist is left false - which also leaves Flags
// at its zero value. For a symlink, [os.Lstat] describes
// the symlink itself, not its target.
//
// A caller should check field Flags.isExist (or method
// [Flags.IsExist]) before assuming that FileInfo is non-nil. 
// .
func PathInfo(path string) (os.FileInfo, Flags, error) {
     var F Flags 
     if path == "" {
        return nil, F, errors.New("fu.pathinfo: missing path")
        }
     var FI os.FileInfo 
     var e error
     FI, e = os.Lstat(path)
     if e == nil { F.isExist = true } // More processing below!
     // Now we short-circuit 
     if e != nil {
        if errors.Is(e, fs.ErrNotExist) {
           F.isExist = false // Redundant :) 
           return nil, F, nil
         } else {
           // Some deeper OS-level error
           return nil, F, fmt.Errorf("pathinfo<%s>: %w", path, e)
         }
      }
      // Item exists! Let's set some flags. 
     F.isExist = true 
     F.isDir   = FI.IsDir()
     F.isFile  = FI.Mode().IsRegular() && !FI.IsDir()
     F.isSymlink = (0 != (FI.Mode() & os.ModeSymlink))
     F.isDirlike = F.isDir || F.isSymlink
     
     if F.isFile {
        F.fsoType = FSO_type_FILE
      } else if F.isDir  {
        F.fsoType = FSO_type_DIRR
      } else if F.isSymlink {
        F.fsoType = FSO_type_SYML
      } else {
        F.fsoType = FSO_type_OTHR
      }

     // fmt.Fprintf(os.Stderr, "<%s> Abs<%t> Local<%t> Valid <%t> \n",
     //  anFP, pFPs.GotAbs, pFPs.Local, pFPs.Valid)
     return FI, F, nil
}

func (f Flags) String() string {
     if !f.isExist { return "NIL" } else { return string(f.fsoType) } 
}
