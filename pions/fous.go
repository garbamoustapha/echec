package pions

import (
	"echec/echequier"
)

type Fous struct{
	nom, couleur     string
	point            int8
	positionActuelle echequier.Carreau
	bouffer bool
	Deplacement []string
}

func (f *Fous)ReturnNomInterface()string{
	return f.nom
}

func (f *Fous) ReturnCouleurInterface() string {
	return f.couleur
}

func (p* Fous)ReturnPositionActuelle()string{
	return p.positionActuelle.Num
}


func (f *Fous)GetCarreauInterface(c echequier.Carreau){
	f.positionActuelle=c
}

func (f *Fous) SetCarreauInterface()( c echequier.Carreau){
	return f.positionActuelle
}

func(f *Fous)QuitCarreauInterface(){
	f.positionActuelle=echequier.Carreau{}
}

func (f* Fous) DeplacerPionInterface(positionF string)bool{
	f.GetDeplacement()
	if echequier.Deplacer(f.positionActuelle.Num,positionF,f) && echequier.EstDansDeplacement(f.Deplacement,positionF) {
		echequier.LibereCarreaux(f.positionActuelle.Num,f)
		f.QuitCarreauInterface()
		f.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF,f)
		return true
	}
 return false
}

func (f*Fous)GetDeplacement(){
	f.Deplacement=echequier.DeplacementDiagonale(f,f.positionActuelle.Num)
	//fmt.Println(f.deplacement)
}

func NewFousBlanc(pos string) *Fous {
	var f = new(Fous)
	f.nom = "f"
	f.point = 5
	f.couleur="blanc"
	f.bouffer=false
	f.positionActuelle=echequier.GiveCarreau(pos,f)
	echequier.GetPion(pos,f)
	return f
}

func NewFousNoir(pos string) *Fous {
	var f = new(Fous)
	f.nom = "f"
	f.point = 5
	f.couleur="noir"
	f.bouffer=false
	f.positionActuelle=echequier.GiveCarreau(pos,f)
	echequier.GetPion(pos,f)
	return f
}

func (f* Fous) EtreBouffer(){
	f.bouffer=true
}

func(f* Fous) EstBouffer() bool{
	return f.bouffer
}

func(f *Fous)SetDeplacement() []string{
	return f.Deplacement
}