package fileutils

import(
	S "strings"
)

func (p *Filepaths) TrimPathSepSuffixes() {
     if p.AbsFP != "" && p.AbsFP != "/" && p.AbsFP != PathSep {
     	p.AbsFP = trimPathSepSuffix(p.AbsFP)
	}
     if p.RelFP != "" && p.RelFP != "/" && p.RelFP != PathSep {
     	p.RelFP = trimPathSepSuffix(p.RelFP)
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
     if p.AbsFP != "" && p.AbsFP != "/" && p.AbsFP != PathSep {
     	p.AbsFP = ensurePathSepSuffix(p.AbsFP)
	}
     if p.RelFP != "" && p.RelFP != "/" && p.RelFP != PathSep {
     	p.RelFP = ensurePathSepSuffix(p.RelFP)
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

