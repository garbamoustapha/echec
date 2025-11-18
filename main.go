package main

import (
	"echec/echequier"
	"echec/pions"
	"fmt"
	//"time"
)

var (
	roiBlanc= pions.NewRoiBlanc()
	dameBlanc        = pions.NewDameBlanc()
	toursBlanc1      = pions.NewToursBlanc("1h")
	toursBlanc2      = pions.NewToursBlanc("1a")
	chavaliersBlanc1 = pions.NewChavaliersBlanc("1b")
	chavaliersBlanc2 = pions.NewChavaliersBlanc("1g")
	fousBlanc1       = pions.NewFousBlanc("1c")
	fousBlanc2       = pions.NewFousBlanc("1f")
	pionBlanc        = pions.NewPionBlanc()

	roiNoir         = pions.NewRoiNoir()
	dameNoir        = pions.NewDameNoir()
	toursNoir1      = pions.NewToursNoir("8h")
	toursNoir2      = pions.NewToursNoir("8a")
	chavaliersNoir1 = pions.NewChavaliersNoir("8b")
	chavaliersNoir2 = pions.NewChavaliersNoir("8g")
	fousNoir1       = pions.NewFousNoir("8c")
	fousNoir2       = pions.NewFousNoir("8f")
	pionNoir        = pions.NewPionNoir()

	joueur       string
	arret, echec bool
)

func debutDuJeux() {

}

func estEnEchec() bool {
	echec = false
	if memeCouleur(joueur, "noir") {
		echec = estEnEChecBlanc()
		fmt.Println(" on cherche l'echec chez les blanc")
		return echec
	}
	if memeCouleur(joueur, "blanc") {
		echec = estEnEChecNoir()
		fmt.Println(" on cherche l'echec chez les noir")
		return echec
	}
	return echec
}

func estEnEChecBlanc() bool {
	if echequier.Echec(roiBlanc, roiNoir) {
		return true
	}
	if echequier.Echec(roiBlanc, dameNoir) {
		return true
	}
	if echequier.Echec(roiBlanc, fousNoir1) {
		return true
	}
	if echequier.Echec(roiBlanc, fousNoir2) {
		return true
	}
	if echequier.Echec(roiBlanc, toursNoir1) {
		return true
	}
	if echequier.Echec(roiBlanc, toursNoir2) {
		return true
	}
	if echequier.Echec(roiBlanc, chavaliersNoir1) {
		return true
	}
	if echequier.Echec(roiBlanc, chavaliersNoir2) {
		return true
	}
	// for i := 0; i < 8; i++ {
	// 	if echequier.Echec(roiBlanc, &pionNoir[i]) {
	// 		return true
	// 	}
	// }
	return false
}

func estEnEChecNoir() bool {
	if echequier.Echec(roiNoir, roiBlanc) {
		return true
	}
	if echequier.Echec(roiNoir, dameBlanc) {
		return true
	}
	if echequier.Echec(roiNoir, fousBlanc1) {
		return true
	}
	if echequier.Echec(roiNoir, fousBlanc2) {
		return true
	}
	if echequier.Echec(roiNoir, toursBlanc1) {
		return true
	}
	if echequier.Echec(roiNoir, toursBlanc2) {
		return true
	}
	if echequier.Echec(roiNoir, chavaliersBlanc1) {
		return true
	}
	if echequier.Echec(roiNoir, chavaliersBlanc2) {
		return true
	}
	// for i := 0; i < 8; i++ {
	// 	if echequier.Echec(roiNoir, &pionBlanc[i]) {
	// 		return true
	// 	}
	// }
	return false

}

func arreterPartie(a string, b string) bool {
	if string(a) == "0" && string(b) == "0" {
		fmt.Println("bye bye")
		arret = true
		return arret
	}
	arret = false
	return arret
}

func verifPosI(pos string) bool {
	if echequier.CarreauExist(pos) && echequier.EstOccuper(pos) {
		return true
	} else {
		fmt.Println("case selectionner est vide")
		return false
	}
}

func noirBlan(col string) string {
	if col == "blanc" {
		return "noir"
	} else {
		return "blanc"
	}
}

func lireDeplacement(joueur string) (a string, b string) {
	fmt.Println("\nle joueur", joueur, ":")
	fmt.Scan(&a)
	fmt.Scanln(&b)
	//fmt.Println("a=",a,"b=",b)
	for !(verifPosI(a) && echequier.CarreauExist(b)) && !arreterPartie(a, b) {
		fmt.Println("le(s) choix invalide(s)")
		fmt.Println("\nle joueur", joueur, ":")
		fmt.Scan(&a)
		fmt.Scanln(&b)
	}
	return a, b
}

func memeCouleur(c1 string, c2 string) bool {
	return string(c1) == string(c2)
}

func getPion(pos string) (p echequier.Pions, b bool) {
	p = echequier.SetPion(pos)
	b = false
	//fmt.Println(p.ReturnCouleurInterface()," et ", joueur)
	if memeCouleur(joueur, p.ReturnCouleurInterface()) {
		//fmt.Println("ok pour les couleur")
		b = true
	}
	return
}

func deplacerPion(posI string, posF string) bool {
	p, b := getPion(posI)
	if b {
		if p.DeplacerPionInterface(posF) {
			return true
		} else {
			fmt.Println("erreur")
		}
		return false
	} else {
		fmt.Printf("veillez verifier votre deplacement")
		return false
	}
}

func jouer() {

	for {
		joueur = noirBlan(joueur)
		echequier.EchecQuier.Aff()
		posI, poposF := lireDeplacement(joueur)

		if arret {
			break
		}

		for !deplacerPion(posI, poposF) || echec{

			if echec{
				fmt.Println("#### echec ####")
			}

			posI, poposF = lireDeplacement(joueur)

			if arret {
				break
			}
		}
		estEnEchec()
		if arret {
			break
		}
		//	fmt.Println(posI,poposF)
	}

}

func main() {
	jouer()
}
