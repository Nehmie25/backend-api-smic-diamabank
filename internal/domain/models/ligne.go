package models

type Ligne struct {
	Erreur *[]Erreur `xml:"Erreur,attr" binding:"required"`
}
