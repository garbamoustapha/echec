package echequier

type Pions interface {
	ReturnNomInterface() string
	ReturnCouleurInterface() string
	ReturnPositionActuelle()string
	GetCarreauInterface(c Carreau)
	SetCarreauInterface() (c Carreau)
	QuitCarreauInterface()
	DeplacerPionInterface(positionF string) bool
	GetDeplacement()
	SetDeplacement() []string
	EtreBouffer()
	EstBouffer() bool

}
