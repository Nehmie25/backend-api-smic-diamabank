package models

type PositionChange struct {
	NatDec      string `xml:"NatDec,attr" binding:"required,max=2"`
	LigneDec    string `xml:"LigneDec,attr" binding:"required,max=3"`
	IdInstFin   string `xml:"IdInstFin,attr" binding:"required,max=3"`
	Devise      string `xml:"Devise,attr" binding:"required,max=3"`
	PositionOuv string `xml:"PositionOuv,attr" binding:"required,max=15"`
	TotAchat    string `xml:"TotAchat,attr" binding:"required,max=15"`
	TotVente    string `xml:"TotVente,attr" binding:"required,max=15"`
	PositionClo string `xml:"PositionClo,attr" binding:"required,max=15"`
	CoursReeval string `xml:"CoursReeval,attr" binding:"required,max=10"`
	CTV         string `xml:"CTV,attr" binding:"required,max=15"`
}
