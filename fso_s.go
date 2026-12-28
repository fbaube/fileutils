package fileutils

import (
	"fmt"
	S "strings"
//  TL "github.com/fbaube/treelinks"
	HB "github.com/fbaube/humanbytes"
)

func (p *FSObject) String() (s string) {
     return p.Infos()
}

func (p *FSObject) StringWithPermissions() (s string) {
     return p.Infos() + " " + p.perms
}

// ListingString prints:
// rwx,rwx,rwx [or not exist] ... 
// Rawtype (file)Len Name Error? \n 
func (p *FSObject) ListingString() string {

     // If this returns an error, it should 
     // also set the error via interface Errer,
     // so here we ignore the error return value. 
     _, elc := p.Contents()
     if elc != nil {
     	p.SetError(fmt.Errorf("LoadContents: %w", elc))
        return "ERROR:ListingString:" + elc.Error()
        }
     
     var fstp, size, err string
     fstp = S.ToUpper(string(p.fsoType)) 
     // if p.IsFile() { size = fmt.Sprintf("%4d", p.finfo.Size()) }
     if p.isFile { size = fmt.Sprintf("%6s", HB.SizeSI(int(p.finfo.Size()))) }
     err = p.Error()
     return fmt.Sprintf("%s %s %s %s %s",
     	    p.perms, fstp, size, p.finfo.Name(), err)

}

// Echo implements [Stringser].
func (p *FSObject) Echo() string {
	return p.Filepaths.AbsFP
}

// Infos implements [Stringser].
func (p *FSObject) Infos() string {
        var s string 
	if p.IsFile() {
		s = fmt.Sprintf("File[len:%d] ", p.finfo.Size())
		// panic("DERF")
	} else if p.IsDir() {
		s = fmt.Sprintf("Dirr[len:%d] ", p.finfo.Size())
	} else if p.IsSymlink() {
		s = "Symlink "
	} else {
		s = "FSObject:?uninitialized "
	}
	s += p.Filepaths.dispRelToHome
//  s += " " + TL.StringOfUUID(&p.UUID)    
	return s
}

// Debug implements [Stringser].
func (p *FSObject) Debug() string {
	return p.Infos()
}

func boolstring(b bool) string {
     if b { return "Y" }
     return "-"
}

