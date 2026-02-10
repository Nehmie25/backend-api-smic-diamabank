package models

type Erreur struct {
	LigneDec   string `xml:"LigneDec" binding:"required,max=255"`
	NomChamp   string `xml:"NomChamp" binding:"required,max=100"`
	Valeur     string `xml:"Valeur" binding:"required,max=100"`
	CodeErreur string `xml:"CodeErreur" binding:"required,max=6"`
}
