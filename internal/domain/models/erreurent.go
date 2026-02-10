package models

type ErreurENT struct {
	NumDec     string `xml:"NumDec" binding:"required,max=4"`
	NomChamp   string `xml:"NomChamp" binding:"required,max=100"`
	Valeur     string `xml:"Valeur" binding:"required,max=100"`
	CodeErreur string `xml:"CodeErreur" binding:"required,max=6"`
}
