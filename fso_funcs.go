package fileutils

// This file implements interface [FSObjectInfo]
// defined in file fsiteminfo.go 

// NOTE maybe generalize
// it to have the funcs
//  - MustNoContent
//  - MustBeLeaf 

import (
	"time"
	"io/fs"
	FP "path/filepath"
	L "github.com/fbaube/mlog"
)

/*
func (p *Filepaths) Exists()  bool { return p.exists  }
func (p *Filepaths) IsDir ()  bool { return p.isDir   }
func (p *Filepaths) IsFile () bool { return p.isFile  }
func (p *Filepaths) IsSymlink() bool { return p.isSymLink }
func (p *Filepaths) IsDirlike() bool { return p.isDirlike } // dir or symlink
'/

// ===========
//  TYPE INFO 
// ===========

/*
// IsFile is a convenience function.
func (p *FSObject) IsFile() bool {
     	return p./*finfo.* /Mode().IsRegular()
}

// IsDirlike is, well, documented elsewhere.
func (p *FSObject) IsDirlike() bool {
	return p.isDir || (p.fsoType == FSO_type_SYML) //p.IsSymlink
}

func (p *FSObject) IsSymlink() bool {
     	return (0 != (p.finfo.Mode() & os.ModeSymlink))
}
*/

func (p *FSObject) HasMultiHardlinks() bool {
	return (p.nrLinks > 1)
}

// =====================
//  EMBEDDED INTERFACES
// =====================

// Type implements [fs.DirEntry] by returning the [fs.FileMode].
func (p *FSObject) Type() fs.FileMode {
     return p.finfo.Mode()
}

/*
// DirEntryInfo implements [fs.DirEntry] by returning interface [fs.FileInfo].
// This should be named Info but it collides with interface [Stringser).
func (p *FSObject) DirEntryInfo() fs.FileInfo {
     return p.FileInfo
}
*/

func (p *FSObject) IsEmptyFile() bool {
	return p.isFile && p.finfo.Size() == 0 && p.isExist 
}

func (p *FSObject) ModTime() time.Time {
     return p.ModTime()
}

func (p *FSObject) Info() (fs.FileInfo, error) {
     return p.Info()
}

// ResolveSymlinks will follow links until it finds
// something else. NOTE that this can be a SECURITY HOLE. 
func (p *FSObject) ResolveSymlinks() *FSObject {
	if !p.IsSymlink() {
		return nil
	}
	var newPath string
	var e error
	for p.IsSymlink() {
		// func os.Readlink(pathname string) (string, error)
		// func FP.EvalSymlinks(path string) (string, error)
		newPath, e = FP.EvalSymlinks(p.Filepaths.AbsFP)
		if e != nil {
			L.L.Error("fu.RslvSymLx <%s>: %s", p.Filepaths.AbsFP, e.Error())
			// p.SetError(fmt.Errorf("fu.RslvSymLx <%s>: %w", p.Filepaths.AbsFP, e))
			return nil
		}
		println("--> Symlink from:", p.Filepaths.AbsFP)
		println("     resolved to:", newPath)
		p.Filepaths.AbsFP = newPath
		p = NewFSObject(newPath) 
		if p.HasError() {
			panic(p.GetError())
			return nil
		}
		// CHECK IT
	}
	return p
}

/*
func FileInfoString(p fs.FileInfo) string {
     if p == nil { return "<FI:NIL>" }
     return fmt.Sprintf("%s<%s>%d", p.Name(), p.FSObject_type, p.Size())
}

func (p *FSObject) IsDir() bool {
     if p == nil { return false } // "should not happen", but does 
     if p.finfo == nil { println("IsDir got a nil ptr") ; return false } 
     return p.FileInfo.IsDir()
}
*/

