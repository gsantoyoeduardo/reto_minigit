package estado

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/dominio"
	"minigit/interno/indice"
	"minigit/interno/referencias"
)

type CalculadorEstado struct {
	almacen      *almacenamiento.AlmacenObjetos
	lectorCommit *commits.LectorCommit
	lectorArbol  *arboles.LectorArbol
	resolvedor   *referencias.ResolvedorReferencias
}

func NuevoCalculadorEstado(
	almacen *almacenamiento.AlmacenObjetos,
	lectorCommit *commits.LectorCommit,
	lectorArbol *arboles.LectorArbol,
	resolvedor *referencias.ResolvedorReferencias,
) *CalculadorEstado {
	return &CalculadorEstado{
		almacen:      almacen,
		lectorCommit: lectorCommit,
		lectorArbol:  lectorArbol,
		resolvedor:   resolvedor,
	}
}

func (c *CalculadorEstado) Calcular() ([]ResultadoEstado, error) {
	mapaCommit, err := c.obtenerMapaCommit()
	if err != nil {
		return nil, err
	}

	idx, err := indice.CargarIndice()
	if err != nil {
		return nil, err
	}

	mapaIndice := make(map[string]string, len(idx.Entradas))
	for _, e := range idx.Entradas {
		mapaIndice[e.Ruta] = e.Hash
	}

	rutasTrabajo, mapaTrabajo, err := c.leerDirectorioTrabajo()
	if err != nil {
		return nil, err
	}

	var resultados []ResultadoEstado

	for _, ruta := range rutasTrabajo {
		hashW := mapaTrabajo[ruta]
		hashI, enIndice := mapaIndice[ruta]
		hashC, enCommit := mapaCommit[ruta]

		var estado EstadoArchivo

		if !enIndice && !enCommit {
			estado = NuevoNoPreparado
		} else if enIndice && !enCommit {
			if hashW == hashI {
				estado = NuevoPreparado
			} else {
				estado = ModificadoNoPreparado
			}
		} else if !enIndice && enCommit {
			if hashW == hashC {
				continue
			}
			estado = ModificadoNoPreparado
		} else {
			if hashW == hashI && hashI == hashC {
				estado = SinCambios
			} else if hashI != hashC {
				estado = ModificadoPreparado
			} else {
				estado = ModificadoNoPreparado
			}
		}

		if estado == SinCambios {
			continue
		}

		resultados = append(resultados, ResultadoEstado{
			Ruta:   ruta,
			Estado: estado,
		})
	}

	for ruta := range mapaIndice {
		if _, existe := mapaTrabajo[ruta]; existe {
			continue
		}
		resultados = append(resultados, ResultadoEstado{
			Ruta:   ruta,
			Estado: EliminadoPreparado,
		})
	}

	for ruta := range mapaCommit {
		_, enIndice := mapaIndice[ruta]
		_, enTrabajo := mapaTrabajo[ruta]
		if !enIndice && !enTrabajo {
			resultados = append(resultados, ResultadoEstado{
				Ruta:   ruta,
				Estado: EliminadoNoPreparado,
			})
		}
	}

	return resultados, nil
}

func (c *CalculadorEstado) obtenerMapaCommit() (map[string]string, error) {
	mapa := make(map[string]string)

	hashCommit, err := c.resolvedor.ResolverCommitActual()
	if err != nil {
		return mapa, nil
	}

	hashArbol, err := c.lectorCommit.ObtenerArbol(hashCommit)
	if err != nil {
		return mapa, nil
	}

	return c.aplanarArbol(hashArbol, "")
}

func (c *CalculadorEstado) aplanarArbol(hashArbol string, prefijo string) (map[string]string, error) {
	mapa := make(map[string]string)

	entradas, err := c.lectorArbol.LeerEntradas(hashArbol)
	if err != nil {
		return nil, err
	}

	for _, e := range entradas {
		hashHex := dominio.BinarioAHex(e.HashBinario)
		ruta := e.Nombre
		if prefijo != "" {
			ruta = prefijo + "/" + e.Nombre
		}

		if e.Modo == "40000" {
			subMapa, err := c.aplanarArbol(hashHex, ruta)
			if err != nil {
				return nil, err
			}
			for k, v := range subMapa {
				mapa[k] = v
			}
		} else {
			mapa[ruta] = hashHex
		}
	}

	return mapa, nil
}

func (c *CalculadorEstado) leerDirectorioTrabajo() ([]string, map[string]string, error) {
	var rutas []string
	mapa := make(map[string]string)

	err := filepath.WalkDir(".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if ruta == "." {
			return nil
		}

		nombre := filepath.Base(ruta)
		if strings.HasPrefix(nombre, ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if d.IsDir() {
			return nil
		}

		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}

		hash := almacenamiento.CalcularHashBlob(contenido)
		rutaNormalizada := filepath.ToSlash(ruta)
		mapa[rutaNormalizada] = hash
		rutas = append(rutas, rutaNormalizada)

		return nil
	})

	return rutas, mapa, err
}
