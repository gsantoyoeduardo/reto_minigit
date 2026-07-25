package commits

import (
	"fmt"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/objeto"
	"minigit/interno/serializacion"
)

type LectorCommit struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoLectorCommit(almacen *almacenamiento.AlmacenObjetos) *LectorCommit {
	return &LectorCommit{almacen: almacen}
}

func (l *LectorCommit) Leer(hashCommit string) (*objeto.Commit, error) {
	tipo, contenido, err := l.almacen.Leer(hashCommit)
	if err != nil {
		return nil, err
	}
	if tipo != dominio.TipoCommit {
		return nil, fmt.Errorf("el objeto %s es de tipo %s, se esperaba commit", hashCommit[:7], tipo)
	}

	return serializacion.DeserializarCommit(contenido)
}

func (l *LectorCommit) ObtenerArbol(hashCommit string) (string, error) {
	commit, err := l.Leer(hashCommit)
	if err != nil {
		return "", err
	}

	if commit.ArbolHash == "" {
		return "", fmt.Errorf("el commit %s no tiene arbol asociado", hashCommit[:7])
	}

	return commit.ArbolHash, nil
}
