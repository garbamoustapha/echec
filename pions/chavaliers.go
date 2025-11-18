package pions

import (
	"echec/echequier"
	"fmt"
)

type Chavaliers struct{
	nom, couleur     string
	poinc            int8
	positionActuelle echequier.Carreau
	bouffer bool
	Deplacement []string
}

func (c *Chavaliers)ReturnNomInterface()(s string){
	return c.nom
}

func (c *Chavaliers) ReturnCouleurInterface() string {
	return c.couleur
}

func (p* Chavaliers)ReturnPositionActuelle()string{
	return p.positionActuelle.Num
}


func (cC *Chavaliers)GetCarreauInterface(c echequier.Carreau){
	cC.positionActuelle=c
}

func (cC *Chavaliers) SetCarreauInterface()( c echequier.Carreau){
	return cC.positionActuelle
}

func(c *Chavaliers)QuitCarreauInterface(){
	c.positionActuelle=echequier.Carreau{}
}

func (c* Chavaliers) DeplacerPionInterface(positionF string)bool{
	c.GetDeplacement()
	if echequier.Deplacer(c.positionActuelle.Num,positionF,c) && echequier.EstDansDeplacement(c.Deplacement,positionF) {
		echequier.LibereCarreaux(c.positionActuelle.Num,c)
		c.QuitCarreauInterface()
		c.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF,c)
		return true
	}
 return false
}

func (c *Chavaliers) ajouterDansDeplacement(pos string){
	if pos!=""{
		if echequier.DeplacementPossible(pos,c)==0 || echequier.DeplacementPossible(pos,c)==1{
			c.Deplacement=append(c.Deplacement, pos);
		}
	}
}

func (c *Chavaliers) GetDeplacement(){
	hautGauche:=echequier.VoisinHautGauche(echequier.VoisinHaut(c.positionActuelle.Num).Num).Num
	hautDroit:=echequier.VoisinHautDroit(echequier.VoisinHaut(c.positionActuelle.Num).Num).Num

	basGauche:=echequier.VoisinBasGauche(echequier.VoisinBas(c.positionActuelle.Num).Num).Num
	basDroit:=echequier.VoisinBasDroit(echequier.VoisinBas(c.positionActuelle.Num).Num).Num

	gaucheHaut:=echequier.VoisinHautGauche(echequier.VoisinGauche(c.positionActuelle.Num).Num).Num
	gaucheBas:=echequier.VoisinBasGauche(echequier.VoisinGauche(c.positionActuelle.Num).Num).Num

	droitHaut:=echequier.VoisinHautDroit(echequier.VoisinDroit(c.positionActuelle.Num).Num).Num
	droitBas:=echequier.VoisinBasDroit(echequier.VoisinDroit(c.positionActuelle.Num).Num).Num

	c.ajouterDansDeplacement(hautGauche)
	c.ajouterDansDeplacement(hautDroit)
	c.ajouterDansDeplacement(basGauche)
	c.ajouterDansDeplacement(basDroit)
	c.ajouterDansDeplacement(gaucheHaut)
	c.ajouterDansDeplacement(gaucheBas)
	c.ajouterDansDeplacement(droitBas)
	c.ajouterDansDeplacement(droitHaut)

	fmt.Println(c.Deplacement)

}

func NewChavaliersBlanc(pos string) *Chavaliers {
	var c = new(Chavaliers)
	c.nom = "c"
	c.poinc = 3
	c.couleur="blanc"
	c.bouffer=false
	c.positionActuelle=echequier.GiveCarreau(pos,c)
	echequier.GetPion(pos,c)
	return c
}

func NewChavaliersNoir(pos string) *Chavaliers {
	var c = new(Chavaliers)
	c.nom = "c"
	c.poinc = 3
	c.couleur="noir"
	c.bouffer=false
	c.positionActuelle=echequier.GiveCarreau(pos,c)
	echequier.GetPion(pos,c)
	return c
}

func (c* Chavaliers) EtreBouffer(){
	c.bouffer=true
}

func(c* Chavaliers) EstBouffer() bool{
	return c.bouffer
}

func(c *Chavaliers)SetDeplacement() []string{
	return c.Deplacement
}