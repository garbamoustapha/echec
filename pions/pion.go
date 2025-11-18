package pions

import (
	"echec/echequier"
	//"fmt"
)

type deplacement struct {
	dep        []string
	premierDep bool
}

type Pion struct {
	nom, couleur     string
	point            int8
	positionActuelle echequier.Carreau
	bouffer          bool
	deplacement      deplacement
}

func (p *Pion) ReturnNomInterface() string {
	return p.nom
}

func (p *Pion) ReturnPositionActuelle() string {
	return p.positionActuelle.Num
}

func (P *Pion) GetCarreauInterface(c echequier.Carreau) {
	P.positionActuelle = c
}

func (p *Pion) ReturnCouleurInterface() string {
	return p.couleur
}

func (P *Pion) SetCarreauInterface() (c echequier.Carreau) {
	return P.positionActuelle
}

func (p *Pion) QuitCarreauInterface() {
	p.positionActuelle = echequier.Carreau{}
}

func (p *Pion) estBlanc() bool {
	return p.couleur == "blanc"
}
func (p *Pion) estNoir() bool {
	return p.couleur == "noir"
}

func (p *Pion) GetDeplacement() {
	if p.estBlanc() {
		p.GetDeplacementBlanc()
	}

	if p.estNoir() {
		p.GetDeplacementNoir()
	}
}

func (p *Pion) DeplacerPionInterface(positionF string) bool {
	p.GetDeplacement()
	if echequier.Deplacer(p.positionActuelle.Num, positionF, p) && p.estDansDeplacement(positionF) {
		echequier.LibereCarreaux(p.positionActuelle.Num, p)
		p.QuitCarreauInterface()
		p.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF, p)
		// initialiser deplacement
		p.deplacement.premierDep = false
		p.deplacement.dep = []string{}
		return true
	}
	return false
}

func (p *Pion) GetDeplacementBlanc() {

	val := echequier.VoisinHaut(p.positionActuelle.Num).Num

	valBoufG := echequier.VoisinHautGauche(p.positionActuelle.Num).Num
	valBoufD := echequier.VoisinHautDroit(p.positionActuelle.Num).Num
	//fmt.Print(val," ",valBoufD," ",valBoufG)
	if val != "" && echequier.DeplacementPossible(val, p) == 1 {
		p.deplacement.dep = append(p.deplacement.dep, val)
	}
	if valBoufG != "" && echequier.DeplacementPossible(valBoufG, p) == 0 {
		p.deplacement.dep = append(p.deplacement.dep, valBoufG)
	}
	if valBoufD != "" && echequier.DeplacementPossible(valBoufD, p) == 0 {
		p.deplacement.dep = append(p.deplacement.dep, valBoufD)
	}

	// premier saut du pion

	if p.deplacement.premierDep {
		valPremierDep := echequier.VoisinHaut(val).Num

		if valPremierDep != "" && echequier.DeplacementPossible(valPremierDep, p) == 1 {
			p.deplacement.dep = append(p.deplacement.dep, valPremierDep)
		}

	}
	//fmt.Println(p.deplacement)
}

func (p *Pion) GetDeplacementNoir() {
	val := echequier.VoisinBas(p.positionActuelle.Num).Num

	valBoufG := echequier.VoisinBasGauche(p.positionActuelle.Num).Num
	valBoufD := echequier.VoisinBasDroit(p.positionActuelle.Num).Num
	//fmt.Print(val," ",valBoufD," ",valBoufG)
	if val != "" && echequier.DeplacementPossible(val, p) == 1 {
		p.deplacement.dep = append(p.deplacement.dep, val)
	}
	if valBoufG != "" && echequier.DeplacementPossible(valBoufG, p) == 0 {
		p.deplacement.dep = append(p.deplacement.dep, valBoufG)
	}
	if valBoufD != "" && echequier.DeplacementPossible(valBoufD, p) == 0 {
		p.deplacement.dep = append(p.deplacement.dep, valBoufD)
	}

	// premier saut du pion

	if p.deplacement.premierDep {
		valPremierDep := echequier.VoisinBas(val).Num

		if valPremierDep != "" && echequier.DeplacementPossible(valPremierDep, p) == 1 {
			p.deplacement.dep = append(p.deplacement.dep, valPremierDep)
		}

	}
}

func (p *Pion) estDansDeplacement(pos string) bool {
	l := len(p.deplacement.dep)
	//fmt.Println("len",p.deplacement.dep)

	for i := 0; i < l; i++ {
		//fmt.Println("je suis dans deplacement",p.deplacement.dep[i])
		if p.deplacement.dep[i] == pos {
			//fmt.Println("je suis dans deplacement")
			return true
		}
	}
	return false
}

func NewPionBlanc() [8]Pion {
	pos := [8]string{"2a", "2b", "2c", "2d", "2e", "2f", "2g", "2h"}
	var p = [8]Pion{}
	for i := 0; i < 8; i++ {
		p[i].nom = "p"
		p[i].point = 1
		p[i].couleur = "blanc"
		p[i].bouffer = false
		p[i].positionActuelle = echequier.GiveCarreau(pos[i], &p[i])
		echequier.GetPion(pos[i], &p[i])
		p[i].deplacement.premierDep = true
	}
	return p
}

func NewPionNoir() [8]Pion {
	pos := [8]string{"7a", "7b", "7c", "7d", "7e", "7f", "7g", "7h"}
	var p = [8]Pion{}
	for i := 0; i < 8; i++ {
		p[i].nom = "p"
		p[i].point = 1
		p[i].couleur = "noir"
		p[i].bouffer = false
		p[i].positionActuelle = echequier.GiveCarreau(pos[i], &p[i])
		echequier.GetPion(pos[i], &p[i])
		p[i].deplacement.premierDep = true
	}
	return p
}

func (p *Pion) EtreBouffer() {
	p.bouffer = true
}

func (f *Pion) EstBouffer() bool {
	return f.bouffer
}

func (p *Pion) SetDeplacement() []string {
	return p.deplacement.dep
}
