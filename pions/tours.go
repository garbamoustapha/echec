package pions

import(
	"echec/echequier"
	
)

type Tours struct{
	nom, couleur     string
	point            int8
	positionActuelle echequier.Carreau
	bouffer bool
	deplacement []string
}

func (t *Tours)ReturnNomInterface()string{
	return t.nom
}

func (t *Tours) ReturnCouleurInterface() string {
	return t.couleur
}

func (p* Tours)ReturnPositionActuelle()string{
	return p.positionActuelle.Num
}


func (t *Tours)GetCarreauInterface(c echequier.Carreau){
	t.positionActuelle=c
}

func (t *Tours) SetCarreauInterface()( c echequier.Carreau){
	return t.positionActuelle
}

func(t *Tours)QuitCarreauInterface(){
	t.positionActuelle=echequier.Carreau{}
}

func (t* Tours) DeplacerPionInterface(positionF string)bool{
	t.GetDeplacement()
	if echequier.Deplacer(t.positionActuelle.Num,positionF,t) && echequier.EstDansDeplacement(t.deplacement,positionF) {
		echequier.LibereCarreaux(t.positionActuelle.Num,t)
		t.QuitCarreauInterface()
		t.GetCarreauInterface(echequier.EchecQuier.Tapis[positionF])
		echequier.OccupeCarreaux(positionF,t)
		t.deplacement=[]string{}
		return true
	}
 return false
}

func (t *Tours) GetDeplacement(){
	t.deplacement=echequier.DeplacementVerticalHorizontal(t,t.positionActuelle.Num)
 //fmt.Println(t.deplacement)
}

func NewToursBlanc(pos string) *Tours {
	var t = new(Tours)
	t.nom = "t"
	t.point = 8
	t.couleur="blanc"
	t.bouffer=false
	t.positionActuelle=echequier.GiveCarreau(pos,t)
	echequier.GetPion(pos,t)
	return t
}

func NewToursNoir(pos string) *Tours {
	var t = new(Tours)
	t.nom = "t"
	t.point = 8
	t.couleur="noir"
	t.bouffer=false
	t.positionActuelle=echequier.GiveCarreau(pos,t)
	echequier.GetPion(pos,t)
	return t
}

func (t* Tours) EtreBouffer(){
	t.bouffer=true
}

func(t* Tours) EstBouffer() bool{
	return t.bouffer
}

func(t *Tours)SetDeplacement() []string{
	return t.deplacement
}
