package models

type Entete struct {
	Erreur *[]ErreurENT `xml:"Erreur,attr" binding:"required"`
}
