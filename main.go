package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"api.smic.diamabank.com/internal/domain/models"
	_ "github.com/godror/godror"
	"github.com/google/uuid"
)

var db *sql.DB = nil
var err error
var headerXml string = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n"

func main() {
	dataSourceName := `user="SMICPROD" password="lmPPmuFDpHcTc3rfl11U" connectString="172.16.10.80:1521/EXP"`
	db, err = sql.Open("godror", dataSourceName)
	if err != nil {
		log.Fatalf("Error opening database connection: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Error connecting to the database: %v", err)
	}
	fmt.Println("Successfully connected to Oracle Database!")

	//API
	router := http.NewServeMux()
	router.HandleFunc("/transactionchange", TransactionChange)
	router.HandleFunc("/positionchange", PositionChange)
	// router.HandleFunc("/acquittementtc", AcquittementTC)

	server := http.Server{
		Addr:         "172.16.90.108:8181",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  10 * time.Second,
		Handler:      router,
	}

	log.Fatal(server.ListenAndServe())
}

// Déclaration
func TransactionChange(w http.ResponseWriter, r *http.Request) {

	// Exécution procedure stocké
	query := `BEGIN SMICPROD.GEN_TRANSCHANGE(); END;`
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Collecte des données pour la balise declaration
	row, err := db.Query("SELECT NumDec, BanqueEmtr, TypDec, NbrDec, DatDec FROM DIAMA.DECTRANSCHANGE")
	if err != nil {
		log.Fatal("Error executing query declaration : ", err)
	}
	defer row.Close()

	var declarationInfo models.DeclarationTC
	if row.Next() {
		if err := row.Scan(&declarationInfo.NumDec, &declarationInfo.BanqueEmtr, &declarationInfo.TypDec,
			&declarationInfo.NbrDec, &declarationInfo.DatDec); err != nil {
			log.Fatal("Error scanning Declaration Info TC :", err)
		}
	}

	// Collecete des données pour formuler la réponse
	rows, err := db.Query("SELECT NatDec, LigneDec, IdInstFin, DeviseAch, DeviseVen, MontantAch, CoursNeg, MontantVen, CTV, DateOpe, HeureOp, DateVal, Contrepartie, Rubrique, NostroAchat, NostroVente FROM DIAMA.SMICTRANSCHANGE")
	if err != nil {
		log.Fatal("Error executing query TRANSCHANGE : ", err)
	}
	defer rows.Close()

	var arr_tc []models.TransactionChange
	for rows.Next() {
		var tc models.TransactionChange

		if err := rows.Scan(&tc.NatDec, &tc.LigneDec, &tc.IdInstFin, &tc.DeviseAch, &tc.DeviseVen,
			&tc.MontantAch, &tc.CoursNeg, &tc.MontantVen, &tc.CTV, &tc.DateOpe, &tc.HeureOp, &tc.DateVal, &tc.Contrepartie,
			&tc.Rubrique, &tc.NostroAchat, &tc.NostroVente); err != nil {
			log.Fatal("Error scanning Transaction Change :", err)
		}

		arr_tc = append(arr_tc, tc)
	}
	if len(arr_tc) > 0 {
		declarationInfo.TransactionChange = arr_tc
	}

	numDec, _ := strconv.Atoi(declarationInfo.NumDec)

	//Préparation de la structure de réponse
	declaration := models.DeclarationTC{
		NumDec:            fmt.Sprintf("%04d", numDec),
		BanqueEmtr:        declarationInfo.BanqueEmtr,
		TypDec:            declarationInfo.TypDec,
		NbrDec:            declarationInfo.NbrDec,
		DatDec:            declarationInfo.DatDec,
		TransactionChange: declarationInfo.TransactionChange,
	}
	response := Response{
		Meta: Meta{
			Status:      "200",
			Message:     "success",
			RequestTime: time.Now().Format("02-01-2006 15:04:05"),
			RequestID:   uuid.NewString(),
		},
		Data: Data{
			Declaration: declaration,
		},
	}

	w.Header().Set("Content-Type", "application/xml;charset='utf-8'")
	xmlData, err := xml.Marshal(response)
	if err != nil {
		http.Error(w, "Erreur lors de l'encodage XML", http.StatusInternalServerError)
		return
	}
	w.Write([]byte(headerXml))
	w.Write(xmlData)

	arr_tc = nil
}

func PositionChange(w http.ResponseWriter, r *http.Request) {

	// Exécution procedure stocké
	query := `BEGIN SMICPROD.GEN_POSICHANGE(); END;`
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	_, err = stmt.ExecContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	// Collecte des données pour la balise Déclaration de position de change
	row, err := db.Query("SELECT NumDec, BanqueEmtr, TypDec, NbrDec, DatDec FROM DIAMA.DECPOSICHANGE")
	if err != nil {
		log.Fatal("Error executing query declaration :", err)
	}
	defer row.Close()

	var decInfoPosi models.DeclarationPC
	if row.Next() {
		if err := row.Scan(&decInfoPosi.NumDec, &decInfoPosi.BanqueEmtr, &decInfoPosi.TypDec,
			&decInfoPosi.NbrDec, &decInfoPosi.DatDec); err != nil {
			log.Fatal("Error scanning Declaration Info PC :", err)
		}
	}

	// Collecte des données pour formuler la réponse
	rows, err := db.Query("SELECT NatDec, LigneDec, IdInstFin, Devise, PositionOuv, TotAchat, TotVente, PositionClo, CoursReeval, CTV FROM DIAMA.SMICPOSICHANGE")
	if err != nil {
		log.Fatal("Error executing query position :", err)
	}
	defer rows.Close()

	var arr_pc []models.PositionChange
	for rows.Next() {
		var pc models.PositionChange

		if err := rows.Scan(&pc.NatDec, &pc.LigneDec, &pc.IdInstFin, &pc.Devise, &pc.PositionOuv,
			&pc.TotAchat, &pc.TotVente, &pc.PositionClo, &pc.CoursReeval, &pc.CTV); err != nil {
			log.Fatal("Error scanning Position Change row : ", err)
		}
		if pc.TotAchat == "" {
			pc.TotAchat = "0"
		}
		if pc.TotVente == "" {
			pc.TotVente = "0"
		}

		arr_pc = append(arr_pc, pc)
	}
	if len(arr_pc) > 0 {
		decInfoPosi.PositionChange = arr_pc
	}

	numDec, _ := strconv.Atoi(decInfoPosi.NumDec)

	// Préparation de la structure de réponse
	declaration := models.DeclarationPC{
		NumDec:         fmt.Sprintf("%04d", numDec),
		BanqueEmtr:     decInfoPosi.BanqueEmtr,
		TypDec:         decInfoPosi.TypDec,
		NbrDec:         decInfoPosi.NbrDec,
		DatDec:         decInfoPosi.DatDec,
		PositionChange: decInfoPosi.PositionChange,
	}
	response := Response{
		Meta: Meta{
			Status:      "200",
			Message:     "success",
			RequestTime: time.Now().Format("02-01-2006 15:04:05"),
			RequestID:   uuid.NewString(),
		},
		Data: Data{
			Declaration: declaration,
		},
	}

	w.Header().Set("Content-Type", "application/xml;charset='utf-8'")
	xmlData, err := xml.Marshal(response)
	if err != nil {
		http.Error(w, "Erreur lors de l'encodage XML", http.StatusInternalServerError)
		return
	}
	// w.Write([]byte(headerXml))
	w.Write([]byte(headerXml))
	w.Write(xmlData)

	arr_pc = nil

}

// Accquittement
// func AcquittementTC(w http.ResponseWriter, r *http.Request) {
// 	// var arrAcqTC []models.AcqDecTC
// 	var acq models.AcqDecTC

// 	// var dateAcq string = r.URL.Query().Get("date")
// 	// if dateAcq == "" {
// 	// 	w.Write([]byte("Saisir une date valide !"))
// 	// 	return
// 	// }

// 	// Exécution procedure stocké
// 	query := `BEGIN DIAMA.GEN_ACQUISITIONDECTC(); END;`
// 	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
// 	defer cancel()

// 	stmt, err := db.PrepareContext(ctx, query)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	defer stmt.Close()

// 	_, err = stmt.ExecContext(ctx)
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	NumDeclarationTC++

// 	// Collecte des données pour formuler la réponse
// 	rows, err := db.Query("SELECT * FROM DIAMA.TRANSACTIONCHANGE_ACQ")
// 	if err != nil {
// 		log.Fatal("Error executing query : ", err)
// 	}
// 	defer rows.Close()

// 	// Cas de Déclaration de Transaction de Change
// 	var arr_tc []models.TransactionChange
// 	for rows.Next() {
// 		var tc models.TransactionChange

// 		if err := rows.Scan(&tc.NatDec, &tc.LigneDec, &tc.LigneDecModif, &tc.NumDecModif, &tc.IdInstFin, &tc.DeviseAch, &tc.DeviseVen,
// 			&tc.MontantAch, &tc.CoursNeg, &tc.MontantVen, &tc.CTV, &tc.DateOpe, &tc.HeureOp, &tc.DateVal, &tc.Contrepartie, &tc.Dealer,
// 			&tc.Rubrique, &tc.NostroAchat, &tc.NostroVente); err != nil {
// 			log.Fatal("Error scanning Transaction Change Acq :", err)
// 		}

// 		arr_tc = append(arr_tc, tc)
// 	}
// 	var decTransactionChange []models.DeclarationTC
// 	decTransactionChange = append(decTransactionChange, models.DeclarationTC{
// 		NumDec:     fmt.Sprintf("%04d", NumDeclarationTC),
// 		BanqueEmtr: "038",
// 		TypDec:     "02",
// 		NbrDec:     strconv.Itoa(len(arr_tc)),
// 		DatDec:     strings.Join(strings.Split(time.Now().Format("02-01-2006"), "-"), ""),
// 		// TransactionChange: &arr_tc,
// 	})
// 	if len(arr_tc) > 0 {
// 		acq.FichierDec = &decTransactionChange
// 	}
// 	// fin Cas de Déclaration de Transaction de Change

// 	// ajouter la date d'acquisition
// 	acq.DateAcq = models.DateAcq{}
// 	// ajouter le statut
// 	acq.Statut = models.Statut{}

// 	// condition de rejet

// }

type Data struct {
	Declaration interface{} `xml:"Declaration"`
}

type Meta struct {
	Status      string `xml:"status"`
	Message     string `xml:"message"`
	RequestTime string `xml:"requestTime"`
	RequestID   string `xml:"requestId"`
}

type Response struct {
	Meta Meta `xml:"meta"`
	Data Data `xml:"data"`
}
