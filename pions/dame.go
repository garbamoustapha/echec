package pions

import (
	"echec/echequier"
	"fmt"
)

type Dame struct {
	nom, couleur     string
	point            int8
	PositionActuelle echequier.Carreau
	bouffer          bool
	deplacement      []string
}

func (d *Dame) ReturnNomInterface() string {
	return d.nom
}

func (d *Dame) ReturnCouleurInterface() string {
	return d.couleur
}

func (p* Dame)ReturnPositionActuelle()string{
	return p.PositionActuelle.Num
}


func (d *Dame) GetCarreauInterface(c echequier.Carreau) {
	d.PositionActuelle = c
}

func (d *Dame) SetCarreauInterface() (c echequier.Carreau) {
	return d.PositionActuelle
}

func (d *Dame) QuitCarreauInterface() {
	d.PositionActuelle = echequier.Carreau{}
}

func (d *Dame) DeplacerPionInterface(positionF string) bool {
	d.GetDeplacement()
	if echequier.Deplacer(d.PositionActuelle.Num, positionF, d) && echequier.EstDansDeplacement(d.deplacement,positionF) {
		echequier.LibereCarreaux(d.PositionActuelle.Num, d)
		d.QuitCarreauInterface()
		d.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF, d)
		fmt.Println("ok")
		return true
	} else {
		fmt.Println("impossible se se deplacer vers ", positionF)
		return false
	}
}

func (d *Dame) GetDeplacement() {
	d.deplacement=echequier.DeplacementDiagonale(d,d.PositionActuelle.Num)
	d.deplacement=append(d.deplacement, echequier.DeplacementVerticalHorizontal(d,d.PositionActuelle.Num)...)
	fmt.Println(d.deplacement)
}

func NewDameBlanc() *Dame {
	var d = new(Dame)
	d.nom = "d"		
	d.point = 10
	d.couleur = "blanc"
	d.bouffer = false
	//d.PositionActuelle=echequier.GiveCarreau("1d",d)
	d.GetCarreauInterface(echequier.GiveCarreau("1d", d))
	echequier.GetPion("1d", d)
	return d
}

func NewDameNoir() *Dame {
	var d = new(Dame)
	d.nom = "d"
	d.point = 10
	d.couleur = "noir"
	d.bouffer = false
	d.PositionActuelle = echequier.GiveCarreau("8d", d)
	echequier.GetPion("8d", d)
	return d
}

func (d* Dame) EtreBouffer(){
	d.bouffer=true
}

func(d* Dame) EstBouffer() bool{
	return d.bouffer
}

func(d *Dame)SetDeplacement() []string{
	return d.deplacement
}