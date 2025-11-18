package pions

import (
	"echec/echequier"
	"fmt"
)

type Roi struct {
	nom, couleur     string
	point            int8
	positionActuelle echequier.Carreau
	Deplacement []string
}

func (r *Roi) ReturnNomInterface() string {
	return r.nom
}

func (r *Roi) ReturnCouleurInterface() string {
	return r.couleur
}

func (p* Roi)ReturnPositionActuelle()string{
	return p.positionActuelle.Num
}


func (r *Roi) SetCarreauInterface() (c echequier.Carreau) {
	return r.positionActuelle
}

func (r *Roi) GetCarreauInterface(c echequier.Carreau) {
	r.positionActuelle = c
}

func (r *Roi) QuitCarreauInterface() {
	r.positionActuelle = echequier.Carreau{}
}

func (r *Roi) DeplacerPionInterface(positionF string) bool {
	r.GetDeplacement()
	if echequier.Deplacer(r.positionActuelle.Num, positionF, r) && echequier.EstDansDeplacement(r.Deplacement,positionF){
		echequier.LibereCarreaux(r.positionActuelle.Num, r)
		r.QuitCarreauInterface()
		r.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF, r)
		r.Deplacement=[]string{}
		return true
	}
	r.Deplacement=[]string{}
	return false
}

func (r *Roi) GetDeplacement(){
	valB:=echequier.VoisinBas(r.positionActuelle.Num).Num
	valBG:=echequier.VoisinBasGauche(r.positionActuelle.Num).Num
	valBD:=echequier.VoisinBasDroit(r.positionActuelle.Num).Num

	valH:=echequier.VoisinHaut(r.positionActuelle.Num).Num
	valHD:=echequier.VoisinHautDroit(r.positionActuelle.Num).Num
	valHG:=echequier.VoisinHautGauche(r.positionActuelle.Num).Num

	valD:=echequier.VoisinDroit(r.positionActuelle.Num).Num
	valG:=echequier.VoisinGauche(r.positionActuelle.Num).Num
	//fmt.Println("B:",valB,"; Bd:",valBD,"; Bg:",valBG,"; d:",valD,"; g:",valG,"; H:",valH,"; Hd:",valHD,"; Hg:",valHG)

	if valB!=""{
		if echequier.DeplacementPossible(valB,r)==1 || echequier.DeplacementPossible(valB,r)==0{
			r.Deplacement=append(r.Deplacement, valB)
		}
	}
	if valBG!="" {
		if echequier.DeplacementPossible(valBG,r)==1 || echequier.DeplacementPossible(valBG,r)==0{
			r.Deplacement=append(r.Deplacement, valBG)
		}
	}
	if valBD!="" {
		if echequier.DeplacementPossible(valB,r)==1 || echequier.DeplacementPossible(valB,r)==0{
			r.Deplacement=append(r.Deplacement, valBD)
		}
	}

	if valH!=""{
		if echequier.DeplacementPossible(valH,r)==1 || echequier.DeplacementPossible(valH,r)==0{
			r.Deplacement=append(r.Deplacement, valH)
		}
	}
	if valHD!="" {
		if echequier.DeplacementPossible(valHD,r)==1 || echequier.DeplacementPossible(valHD,r)==0{
			r.Deplacement=append(r.Deplacement, valHD)
		}
	}
	if valHG!="" {
		if echequier.DeplacementPossible(valHG,r)==1 || echequier.DeplacementPossible(valHG,r)==0{
			r.Deplacement=append(r.Deplacement, valHG)
		}
	}

	if valG!=""{
		if echequier.DeplacementPossible(valG,r)==1 || echequier.DeplacementPossible(valG,r)==0{
			r.Deplacement=append(r.Deplacement, valG)
		}
	}
	if valD!=""{
		if echequier.DeplacementPossible(valD,r)==1 || echequier.DeplacementPossible(valD,r)==0{
			r.Deplacement=append(r.Deplacement, valD)
		}
	}
	//pion adverse
	fmt.Println(r.Deplacement)
}

func NewRoiBlanc() *Roi {
	var r = new(Roi)
	r.nom = "r"
	r.point = 100
	r.couleur = "blanc"
	r.positionActuelle = echequier.GiveCarreau("1e", r)
	echequier.GetPion("1e", r)
	return r
}


func NewRoiNoir() *Roi {
	var r = new(Roi)
	r.nom = "r"
	r.point = 100
	r.couleur = "noir"
	r.positionActuelle = echequier.GiveCarreau("8e", r)
	echequier.GetPion("8e", r)
	return r
}

func(r*Roi) EtreBouffer(){}
func(r*Roi) EstBouffer() bool{return false}

func(r *Roi)SetDeplacement() []string{
	return r.Deplacement
}