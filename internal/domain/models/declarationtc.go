package models

type DeclarationTC struct {
	NumDec            string              `xml:"NumDec,attr" binding:"required,max=4"`
	BanqueEmtr        string              `xml:"BanqueEmtr,attr" binding:"required,max=3"`
	TypDec            string              `xml:"TypDec,attr" binding:"required,max=2"`
	NbrDec            string              `xml:"NbrDec,attr" binding:"required,max=3"`
	DatDec            string              `xml:"DatDec,attr" binding:"required,max=8"`
	TransactionChange []TransactionChange `xml:"TransactionChange"`
}
