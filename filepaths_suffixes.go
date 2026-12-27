package fileutils

import(
	S "strings"
)

func (p *Filepaths) TrimPathSepSuffixes() {
     if p.absFP != "" && p.absFP != "/" && p.absFP != PathSep {
     	p.absFP = trimPathSepSuffix(p.absFP)
	}
     if p.relFP != "" && p.relFP != "/" && p.relFP != PathSep {
     	p.relFP = trimPathSepSuffix(p.relFP)
	}
     if p.dispRelToHome != "" && p.dispRelToHome != "/" && p.dispRelToHome != PathSep {
     	p.dispRelToHome = trimPathSepSuffix(p.dispRelToHome)
	}
}

func trimPathSepSuffix(s string) string {
     if	S.HasSuffix(s, "/")     { s = s[0:len(s)-1] }
     if	S.HasSuffix(s, PathSep) { s = s[0:len(s)-1] }
     return s
}

func (p *Filepaths) EnsurePathSepSuffixes() {
     if p.absFP != "" && p.absFP != "/" && p.absFP != PathSep {
     	p.absFP = ensurePathSepSuffix(p.absFP)
	}
     if p.relFP != "" && p.relFP != "/" && p.relFP != PathSep {
     	p.relFP = ensurePathSepSuffix(p.relFP)
	}
     if p.dispRelToHome != "" && p.dispRelToHome != "/" && p.dispRelToHome != PathSep {
     	p.dispRelToHome = ensurePathSepSuffix(p.dispRelToHome)
	}
}

func ensurePathSepSuffix(s string) string {
     if	!(S.HasSuffix(s, "/") || S.HasSuffix(s, PathSep)) {
     	s += "/"
	}
     return s
}

