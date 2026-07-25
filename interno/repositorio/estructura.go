package repositorio

type EstructuraRepositorio struct {
	RutaMinigit string
	Raiz        string
}

func (e *EstructuraRepositorio) RutaObjetos() string {
	return e.RutaMinigit + "/objects"
}

func (e *EstructuraRepositorio) RutaRefs() string {
	return e.RutaMinigit + "/refs"
}

func (e *EstructuraRepositorio) RutaRefsHeads() string {
	return e.RutaMinigit + "/refs/heads"
}

func (e *EstructuraRepositorio) RutaHEAD() string {
	return e.RutaMinigit + "/HEAD"
}

func (e *EstructuraRepositorio) RutaIndice() string {
	return e.RutaMinigit + "/index"
}

func (e *EstructuraRepositorio) RutaConfig() string {
	return e.RutaMinigit + "/config"
}
