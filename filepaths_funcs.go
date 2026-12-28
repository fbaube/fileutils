package fileutils

// GET/SET
/*
func (p *Filepaths) AbsFP() string { return p.absFP } 
func (p *Filepaths) RelFP() string { return p.relFP }
func (p *Filepaths) RelTo() string { return p.relTo }
func (p *Filepaths) SetAbsFP(s string) { p.absFP = s }
func (p *Filepaths) SetRelFP(s string) { p.relFP = s }
func (p *Filepaths) SetRelTo(s string) { p.relTo = s }
*/
func (p *Filepaths) CreFP()    string { return p.creFP }
func (p *Filepaths) CreRelTo() string { return p.creRelTo } 
func (p *Filepaths) DispFP()   string { return p.dispRelToHome  }

// BOOLEANS for FSO 
func (p *Filepaths) CreIsAbs() bool { return p.creIsAbs }
func (p *Filepaths) IsLocal()  bool { return p.isLocal }
func (p *Filepaths) IsValid()  bool { return p.isValid }

