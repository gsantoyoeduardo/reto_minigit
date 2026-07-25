package dominio

import "fmt"

type TipoObjeto string

const (
	TipoBlob   TipoObjeto = "blob"
	TipoArbol  TipoObjeto = "tree"
	TipoCommit TipoObjeto = "commit"
)

func (t TipoObjeto) Validar() error {
	switch t {
	case TipoBlob, TipoArbol, TipoCommit:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrTipoObjetoInvalido, t)
	}
}
