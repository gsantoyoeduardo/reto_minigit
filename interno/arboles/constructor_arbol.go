package arboles

import (
	"fmt"
	"sort"
	"strings"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/indice"
	"minigit/interno/objeto"
	"minigit/interno/serializacion"
)

type ConstructorArbol struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoConstructorArbol(almacen *almacenamiento.AlmacenObjetos) *ConstructorArbol {
	return &ConstructorArbol{almacen: almacen}
}

func (c *ConstructorArbol) ConstruirDesdeDirectorio(rutaDir string) (string, error) {
	guardarBlob := func(contenido []byte) (string, error) {
		return c.almacen.Guardar(dominio.TipoBlob, contenido)
	}
	guardarArbol := func(contenido []byte) (string, error) {
		return c.almacen.Guardar(dominio.TipoArbol, contenido)
	}

	arbol, err := objeto.CrearArbolDesdeDirectorio(rutaDir, guardarBlob, guardarArbol)
	if err != nil {
		return "", err
	}

	datos := serializacion.SerializarArbol(arbol.Entradas)
	hash, err := c.almacen.Guardar(dominio.TipoArbol, datos)
	if err != nil {
		return "", err
	}

	return hash, nil
}

func (c *ConstructorArbol) ConstruirDesdeIndice(ind *indice.Indice) (string, error) {
	if len(ind.Entradas) == 0 {
		return "", fmt.Errorf("indice vacio")
	}

	return c.construirArbol(ind.Entradas)
}

func (c *ConstructorArbol) construirArbol(entradas []indice.EntradaIndice) (string, error) {
	var archivos []indice.EntradaIndice
	subGrupos := make(map[string][]indice.EntradaIndice)

	for _, e := range entradas {
		idx := strings.Index(e.Ruta, "/")
		if idx == -1 {
			archivos = append(archivos, e)
		} else {
			dir := e.Ruta[:idx]
			subRuta := e.Ruta[idx+1:]
			subGrupos[dir] = append(subGrupos[dir], indice.EntradaIndice{
				Hash: e.Hash,
				Ruta: subRuta,
			})
		}
	}

	var entradasArbol []objeto.EntradaArbol

	sort.Slice(archivos, func(i, j int) bool {
		return archivos[i].Ruta < archivos[j].Ruta
	})
	for _, arch := range archivos {
		hashBin, err := dominio.HexABinario(arch.Hash)
		if err != nil {
			return "", fmt.Errorf("hash invalido para '%s': %w", arch.Ruta, err)
		}
		entradasArbol = append(entradasArbol, objeto.EntradaArbol{
			Modo:        "100644",
			Nombre:      arch.Ruta,
			HashBinario: hashBin,
		})
	}

	nombresDir := make([]string, 0, len(subGrupos))
	for n := range subGrupos {
		nombresDir = append(nombresDir, n)
	}
	sort.Strings(nombresDir)

	for _, nombreDir := range nombresDir {
		subHash, err := c.construirArbol(subGrupos[nombreDir])
		if err != nil {
			return "", fmt.Errorf("error construyendo subarbol '%s': %w", nombreDir, err)
		}
		hashBin, err := dominio.HexABinario(subHash)
		if err != nil {
			return "", fmt.Errorf("hash invalido para subarbol '%s': %w", nombreDir, err)
		}
		entradasArbol = append(entradasArbol, objeto.EntradaArbol{
			Modo:        "40000",
			Nombre:      nombreDir,
			HashBinario: hashBin,
		})
	}

	sort.Slice(entradasArbol, func(i, j int) bool {
		return entradasArbol[i].Nombre < entradasArbol[j].Nombre
	})

	datos := serializacion.SerializarArbol(entradasArbol)
	return c.almacen.Guardar(dominio.TipoArbol, datos)
}
