package dominio

import "errors"

var (
	ErrNoEsRepositorio        = errors.New("no se encontro un repositorio minigit")
	ErrRepositorioExistente   = errors.New("el repositorio ya existe")
	ErrObjetoNoEncontrado     = errors.New("objeto no encontrado")
	ErrObjetoCorrupto         = errors.New("objeto corrupto")
	ErrTipoObjetoInvalido     = errors.New("tipo de objeto invalido")
	ErrIndiceCorrupto         = errors.New("indice corrupto")
	ErrReferenciaNoEncontrada = errors.New("referencia no encontrada")
	ErrReferenciaInvalida     = errors.New("referencia invalida")
	ErrRamaExistente          = errors.New("la rama ya existe")
	ErrRamaNoEncontrada       = errors.New("rama no encontrada")
	ErrCambiosLocales         = errors.New("hay cambios locales sin guardar")
	ErrRutaFueraRepositorio   = errors.New("la ruta esta fuera del repositorio")
	ErrCommitSinMensaje       = errors.New("el commit debe tener un mensaje")
	ErrHashNoCoincide         = errors.New("el hash del objeto no coincide")
	ErrNombreRamaInvalido     = errors.New("nombre de rama invalido")
)
