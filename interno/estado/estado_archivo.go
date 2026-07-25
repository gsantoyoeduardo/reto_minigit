package estado

type EstadoArchivo string

const (
	SinCambios            EstadoArchivo = "sin_cambios"
	NuevoNoPreparado      EstadoArchivo = "nuevo_no_preparado"
	NuevoPreparado        EstadoArchivo = "nuevo_preparado"
	ModificadoNoPreparado EstadoArchivo = "modificado_no_preparado"
	ModificadoPreparado   EstadoArchivo = "modificado_preparado"
	EliminadoNoPreparado  EstadoArchivo = "eliminado_no_preparado"
	EliminadoPreparado    EstadoArchivo = "eliminado_preparado"
)

type ResultadoEstado struct {
	Ruta   string
	Estado EstadoArchivo
}
