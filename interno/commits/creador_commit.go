package commits

import (
	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/objeto"
)

type CreadorCommit struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoCreadorCommit(almacen *almacenamiento.AlmacenObjetos) *CreadorCommit {
	return &CreadorCommit{almacen: almacen}
}

func (c *CreadorCommit) Crear(arbolHash string, mensaje string) (string, error) {
	commit, err := objeto.CrearCommit(arbolHash, "", mensaje)
	if err != nil {
		return "", err
	}

	datos := commit.Serializar()
	hash, err := c.almacen.Guardar(dominio.TipoCommit, datos)
	if err != nil {
		return "", err
	}

	return hash, nil
}

func (c *CreadorCommit) CrearConPadre(arbolHash string, padreHash string, mensaje string) (string, error) {
	commit, err := objeto.CrearCommit(arbolHash, padreHash, mensaje)
	if err != nil {
		return "", err
	}

	datos := commit.Serializar()
	hash, err := c.almacen.Guardar(dominio.TipoCommit, datos)
	if err != nil {
		return "", err
	}

	return hash, nil
}
