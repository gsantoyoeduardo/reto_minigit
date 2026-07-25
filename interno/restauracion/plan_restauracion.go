package restauracion

type AccionRestauracion int

const (
	CrearArchivo AccionRestauracion = iota
	EliminarArchivo
	CrearDirectorio
	EliminarDirectorio
)

type PasoRestauracion struct {
	Accion    AccionRestauracion
	Ruta      string
	Contenido []byte
}

type PlanRestauracion struct {
	Pasos []PasoRestauracion
}

func (p *PlanRestauracion) Agregar(paso PasoRestauracion) {
	p.Pasos = append(p.Pasos, paso)
}

func (p *PlanRestauracion) EsVacio() bool {
	return len(p.Pasos) == 0
}
