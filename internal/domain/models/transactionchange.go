package models

type TransactionChange struct {
	NatDec   string `xml:"NatDec,attr" binding:"required,max=2"`
	LigneDec string `xml:"LigneDec,attr" binding:"required,max=255"`
	// LigneDecModif string `xml:"LigneDecModif,omitempty" binding:"max=255"`
	// NumDecModif   string `xml:"NumDecModif,attr" binding:"max=4"`
	IdInstFin    string `xml:"IdInstFin,attr" binding:"required,max=3"`
	DeviseAch    string `xml:"DeviseAch,attr" binding:"required,max=3"`
	DeviseVen    string `xml:"DeviseVen,attr" binding:"required,max=3"`
	MontantAch   string `xml:"MontantAch,attr" binding:"required,max=15"`
	CoursNeg     string `xml:"CoursNeg,attr" binding:"required,max=10"`
	MontantVen   string `xml:"MontantVen,attr" binding:"required,max=15"`
	CTV          string `xml:"CTV,attr" binding:"required,max=15"`
	DateOpe      string `xml:"DateOpe,attr" binding:"required,max=8"`
	HeureOp      string `xml:"HeureOp,attr" binding:"required,max=6"`
	DateVal      string `xml:"DateVal,attr" binding:"required,max=8"`
	Contrepartie string `xml:"Contrepartie,attr" binding:"required"`
	// Dealer        string `xml:"Dealer,attr" binding:"required"`
	Rubrique    string `xml:"Rubrique,attr" binding:"required"`
	NostroAchat string `xml:"NostroAchat,attr" binding:"required,max=11"`
	NostroVente string `xml:"NostroVente,attr" binding:"required,max=11"`
}
