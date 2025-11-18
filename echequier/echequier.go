package echequier

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	//"time"
)

type Carreau struct {
	Num, Couleur string
	Occupe       bool
	Pion         Pions
}

type Echequier struct {
	Tapis map[string]Carreau
}

var EchecQuier = New()
var TabI = []int{1, 2, 3, 4, 5, 6, 7, 8}
var TabC = []string{"a", "b", "c", "d", "e", "f", "g", "h"}

func New() Echequier {
	var e Echequier
	e.Tapis = make(map[string]Carreau)
	couleur := []string{"noir", "blanc"}

	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			var c Carreau
			c.Num = fmt.Sprint(TabI[i], TabC[j])
			c.Couleur = couleur[(j+i)%2]
			c.Occupe = false
			e.Tapis[c.Num] = c
		}
	}

	return e
}

func (e *Echequier) Affichage() {
	i := 0
	for _, val := range EchecQuier.Tapis {
		if val.Pion == nil {
			fmt.Print("{", val.Num, " ", val.Couleur, " ", val.Occupe, " ", "nil}  ")
		} else {
			fmt.Print("{", val.Num, " ", val.Couleur, " ", val.Occupe, " ", val.Pion, "}  ")
		}
		//time.Sleep(time.Second)
		i++
		if i%1 == 0 {
			fmt.Println()
		}
	}
}

var aff [64]string = nNewAff()

func nNewAff() [64]string {
	s := [64]string{}
	comp := 0
	for i := 7; i >= 0; i-- {
		for j := 0; j < 8; j++ {
			s[comp] = fmt.Sprint(TabI[i], TabC[j])
			comp++
		}
	}
	//fmt.Println("okokok")
	return s
}

func saut2Ligne(){
	fmt.Println()
	fmt.Println()
}

func (e *Echequier) Aff() {
	//fmt.Println(aff)
	comp := 1
	a := 0
	noir:=1
	saut2Ligne()
	fmt.Print("   ")
	for i := 0; i < 8; i++ {
		fmt.Print(".", TabC[i], "    ")
	}
	fmt.Println("\n   -----------------------------------------------")
	for i := 0; i < 64; i++ {
		if comp%8 == 1 {
			fmt.Print( TabI[7-a],".","|")
		}

		if noir%2 ==0{
			fmt.Print("-")
		}else{
			fmt.Print(" ")
		}
		 p:=EchecQuier.Tapis[aff[i]].Pion
		if p != nil {
			s:=string(p.ReturnCouleurInterface()[0])
			fmt.Print(" ",strings.ToUpper(p.ReturnNomInterface()),s, " |")
		} else {
			fmt.Print("    |")
		}

		if comp%8 == 0 {
			fmt.Print(".", TabI[7-a])
			fmt.Println()
			fmt.Println("   -----------------------------------------------")
			a++
			noir=1-noir
		}
		comp++
		noir++
	}
	fmt.Print("   ")
	for i := 0; i < 8; i++ {
		fmt.Print(".", TabC[i], "    ")
	}
	saut2Ligne()
	time.Sleep(time.Second)
}

func CarreauExist(pos string) bool {
	_, bol := EchecQuier.Tapis[pos] // si l'index n'existe pas
	if bol {
		return true
	}
	fmt.Println(" le case de destination n'existe pas")
	return false
}

func EstOccuper(pos string) (b bool) {
	if EchecQuier.Tapis[pos].Occupe {
		return true
	}
	if !CarreauExist(pos) {
		return true
	}
	return false
}

func EstLibre(pos string) bool {
	if !EstOccuper(pos) {
		return true
	}
	return false
}

func OccupeCarreaux(pos string, p Pions) {
	// fmt.Println("position final avant:",EchecQuier.Tapis[pos],"et pion:",p)
	EchecQuier.Tapis[pos] = Carreau{Occupe: true, Num: EchecQuier.Tapis[pos].Num, Couleur: EchecQuier.Tapis[pos].Couleur, Pion: p}
	// fmt.Println("position final apres:",EchecQuier.Tapis[pos],"et Echequier pion:",EchecQuier.Tapis[pos].Pion)

}

func LibereCarreaux(pos string, p Pions) {
	// fmt.Println("position initial avant:",EchecQuier.Tapis[pos],"et pion:",p)
	EchecQuier.Tapis[pos] = Carreau{Occupe: false, Num: EchecQuier.Tapis[pos].Num, Couleur: EchecQuier.Tapis[pos].Couleur, Pion: nil}
	// fmt.Println("position initial apres:",EchecQuier.Tapis[pos],"et Echequier pion:",EchecQuier.Tapis[pos].Pion)

}

func SetPion(pos string) (p Pions) {
	return EchecQuier.Tapis[pos].Pion
}

func Deplacer(positonI string, positonF string, p Pions) bool {
	if EstOccuper(positonI) {
		if EstLibre(positonF){
			return true
		}else if EstOccuper(positonF) {
			pionBouffe:=SetPion(positonF)
			pionBouffe.EtreBouffer()
			fmt.Println("pas pas")
			return true
		}
	}
	return false
}

func GiveCarreau(pos string, p Pions) (c Carreau) {

	if CarreauExist(pos) && EstLibre(pos) {
		//TakePion(pos,p)
		return EchecQuier.Tapis[pos]
	}

	return c
}

func GetPion(pos string, p Pions) {
	OccupeCarreaux(pos, p)
}

func EstPionPartenaire(moi Pions, lui Pions) bool {
	return moi.ReturnCouleurInterface() == lui.ReturnCouleurInterface()
}

func DeplacementPossible(pos string, p Pions) int {
	if CarreauExist(pos) && EstLibre(pos) {
		return 1 // case libre
	} else if CarreauExist(pos) && !EstPionPartenaire(p, SetPion(pos)) {
		return 0 // pion adversair
	} else if CarreauExist(pos) && EstPionPartenaire(p, EchecQuier.Tapis[pos].Pion) {
		return 2 //mon pion
	}
	return -1
}

//** voisinage**//

func getIndiceAff(pos string) (e int) {
	for i := 0; i < 64; i++ {
		if aff[i] == pos {
			return i
		}
	}
	return
}

func getValueAff(ind int) (e string) {
	if ind >= 0 && ind < 64 {
		return aff[ind]
	}
	return
}

func voisinage(pos string, dif int) (c Carreau) {
	if CarreauExist(pos) {
		i := getIndiceAff(pos)
		value := getValueAff(i - dif)
		if CarreauExist(value) {
			return EchecQuier.Tapis[value]
		}
	}
	return c
}

func estPlusgrand(positonI string, positionF string) bool {
	return positionF > positonI
}

func estSurDiag(positonI string, positionF string, i int) bool {
	entier, _ := strconv.Atoi(string(positonI))
	entierF, _ := strconv.Atoi(string(positionF))
	entier += i
	//fmt.Println(entier,entierF)
	if entier == entierF {
		return true
	}
	return false
}

func VoisinHaut(pos string) (c Carreau) {
	return voisinage(pos, 8)
}

func VoisinHautGauche(pos string) (c Carreau) {
	val := voisinage(pos, 9)
	if val.Num != "" {
		if estSurDiag(string(pos[0]), string(val.Num[0]), 1) {
			return val
		}
	}
	return
}

func VoisinHautDroit(pos string) (c Carreau) {
	val := voisinage(pos, 7)
	if val.Num != "" {
		if estSurDiag(string(pos[0]), string(val.Num[0]), 1) {
			return val
		}
	}
	return
}

func VoisinBas(pos string) (c Carreau) {
	return voisinage(pos, -8)
}

func VoisinBasGauche(pos string) (c Carreau) {
	val := voisinage(pos, -7)
	if val.Num != "" {
		if estSurDiag(string(pos[0]), string(val.Num[0]), -1) {
			return val
		}
	}
	return
}

func VoisinBasDroit(pos string) (c Carreau) {
	val := voisinage(pos, -9)
	if val.Num != "" {
		if estSurDiag(string(pos[0]), string(val.Num[0]), -1) {
			return val
		}
	}
	return
}

func VoisinGauche(pos string) (c Carreau) {
	val := voisinage(pos, 1)
	if val.Num != "" {
		if voisinGDsontOK(pos, val.Num) {
			return val
		}
	}
	return c
}

func VoisinDroit(pos string) (c Carreau) {
	val := voisinage(pos, -1)
	if val.Num != "" {
		if voisinGDsontOK(pos, val.Num) {
			return val
		}
	}
	return c
}

func voisinGDsontOK(positonI string, positonF string) bool {
	return string(positonF[0]) == string(positonI[0])
}

func EstDansDeplacement(dep []string, pos string) bool {
	l := len(dep)
	//fmt.Print("len",l)
	//fmt.Println(dep)

	for i := 0; i < l; i++ {
		//fmt.Println("je suis dans deplacement", dep[i])
		if dep[i] == pos {
			//fmt.Println("je suis dans deplacement")
			return true
		}
	}
	return false
}

func DeplacementVerticalHorizontal(p Pions, pos string) (s []string) {
	voisinHaut := VoisinHaut(pos).Num
	for voisinHaut != "" && (DeplacementPossible(voisinHaut, p) == 0 || DeplacementPossible(voisinHaut, p) == 1) {
		s = append(s, voisinHaut)
		if DeplacementPossible(voisinHaut, p) == 0 {
			break
		}
		voisinHaut = VoisinHaut(voisinHaut).Num
	}

	voisinBas := VoisinBas(pos).Num
	for voisinBas != "" && (DeplacementPossible(voisinBas, p) == 0 || DeplacementPossible(voisinBas, p) == 1) {
		s = append(s, voisinBas)
		if DeplacementPossible(voisinBas, p) == 0 {
			break
		}
		voisinBas = VoisinBas(voisinBas).Num
	}

	voisinGauche := VoisinGauche(pos).Num
	for voisinGauche != "" && (DeplacementPossible(voisinGauche, p) == 0 || DeplacementPossible(voisinGauche, p) == 1) {
		s = append(s, voisinGauche)
		if DeplacementPossible(voisinGauche, p) == 0 {
			break
		}
		voisinGauche = VoisinGauche(voisinGauche).Num
	}

	voisinDroit := VoisinDroit(pos).Num
	for voisinDroit != "" && (DeplacementPossible(voisinDroit, p) == 0 || DeplacementPossible(voisinDroit, p) == 1) {
		s = append(s, voisinDroit)
		if DeplacementPossible(voisinDroit, p) == 0 {
			break
		}
		voisinDroit = VoisinDroit(voisinDroit).Num
	}
	return s
}

func DeplacementDiagonale(p Pions, pos string) (s []string) {
	voisinHautG := VoisinHautGauche(pos).Num
	for voisinHautG != "" && (DeplacementPossible(voisinHautG, p) == 0 || DeplacementPossible(voisinHautG, p) == 1) {
		s = append(s, voisinHautG)
		if DeplacementPossible(voisinHautG, p) == 0 {
			break
		}
		voisinHautG = VoisinHautGauche(voisinHautG).Num
	}

	voisinHautDroit := VoisinHautDroit(pos).Num
	for voisinHautDroit != "" && (DeplacementPossible(voisinHautDroit, p) == 0 || DeplacementPossible(voisinHautDroit, p) == 1) {
		s = append(s, voisinHautDroit)
		if DeplacementPossible(voisinHautDroit, p) == 0 {
			break
		}
		voisinHautDroit = VoisinHautDroit(voisinHautDroit).Num
	}

	voisinBasGauche := VoisinBasGauche(pos).Num
	for voisinBasGauche != "" && (DeplacementPossible(voisinBasGauche, p) == 0 || DeplacementPossible(voisinBasGauche, p) == 1) {
		s = append(s, voisinBasGauche)
		if DeplacementPossible(voisinBasGauche, p) == 0 {
			break
		}
		voisinBasGauche = VoisinBasGauche(voisinBasGauche).Num
	}

	voisinBasDroit := VoisinBasDroit(pos).Num
	for voisinBasDroit != "" && (DeplacementPossible(voisinBasDroit, p) == 0 || DeplacementPossible(voisinBasDroit, p) == 1) {
		s = append(s, voisinBasDroit)
		if DeplacementPossible(voisinBasDroit, p) == 0 {
			break
		}
		voisinBasDroit = VoisinBasDroit(voisinBasDroit).Num
	}
	return
}

func Echec(roi Pions,p Pions) bool{
	//depRoi:=roi.SetDeplacement()
	//lr:=len(depRoi)
	//for i:=0;i<lr;i++{
		p.GetDeplacement()
		if EstDansDeplacement(p.SetDeplacement(),roi.ReturnPositionActuelle()){
			//fmt.Println(p.SetDeplacement())
			return true
		}
	//}
	return false
}

