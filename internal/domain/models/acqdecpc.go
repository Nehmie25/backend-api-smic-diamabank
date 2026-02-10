package models

type AcqDecPC struct {
	FichierDec *[]DeclarationPC `xml:"FichierDec,attr" binding:"required"`
	DateAcq    DateAcq          `xml:"DateAcq,attr" binding:"required"`
	Statut     Statut           `xml:"Statut,attr" binding:"required"`
	Rejet      Rejet            `xml:"Rejet,omitempty"`
}
