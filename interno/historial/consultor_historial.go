package historial

import (
	"errors"
	"fmt"

	"minigit/interno/almacenamiento"
	"minigit/interno/commits"
	"minigit/interno/referencias"
)

var ErrCicloDetectado = errors.New("se detecto un ciclo en el historial de commits")

type ResumenCommit struct {
	Hash    string
	Autor   string
	Fecha   string
	Mensaje string
}

type ConsultorHistorial struct {
	almacen      *almacenamiento.AlmacenObjetos
	lectorCommit *commits.LectorCommit
}

func NuevoConsultorHistorial(almacen *almacenamiento.AlmacenObjetos, lectorCommit *commits.LectorCommit) *ConsultorHistorial {
	return &ConsultorHistorial{
		almacen:      almacen,
		lectorCommit: lectorCommit,
	}
}

func (c *ConsultorHistorial) ObtenerHistorial() ([]ResumenCommit, error) {
	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		return nil, err
	}

	hashHead, err := resolvedor.ResolverCommitActual()
	if err != nil {
		return []ResumenCommit{}, nil
	}

	return c.ObtenerHistorialDesde(hashHead)
}

func (c *ConsultorHistorial) ObtenerHistorialDesde(hashCommit string) ([]ResumenCommit, error) {
	if hashCommit == "" {
		return []ResumenCommit{}, nil
	}

	var historial []ResumenCommit
	visitados := make(map[string]bool)

	hashActual := hashCommit
	for hashActual != "" {
		if visitados[hashActual] {
			return nil, fmt.Errorf("%w en el commit %s", ErrCicloDetectado, hashActual[:7])
		}
		visitados[hashActual] = true

		commit, err := c.lectorCommit.Leer(hashActual)
		if err != nil {
			return nil, fmt.Errorf("error leyendo commit %s: %w", hashActual[:7], err)
		}

		historial = append(historial, ResumenCommit{
			Hash:    hashActual,
			Autor:   commit.Autor,
			Fecha:   commit.Fecha.Format("2006-01-02 15:04:05"),
			Mensaje: commit.Mensaje,
		})

		hashActual = commit.PadreHash
	}

	return historial, nil
}

func (c *ConsultorHistorial) ContarCommits() (int, error) {
	historial, err := c.ObtenerHistorial()
	if err != nil {
		return 0, err
	}
	return len(historial), nil
}
