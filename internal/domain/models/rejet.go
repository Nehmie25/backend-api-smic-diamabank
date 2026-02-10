package models

type Rejet struct {
	Entete Entete `xml:"Entete,attr" binding:"required"`
	Ligne  Ligne  `xml:"Ligne,omitempty"`
}
