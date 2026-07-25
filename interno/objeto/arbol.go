package objeto

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type EntradaArbol struct {
	Modo        string
	Nombre      string
	HashBinario []byte
}

type Arbol struct {
	Hash     string
	Entradas []EntradaArbol
}

func (a *Arbol) Serializar() []byte {
	var datos []byte
	for _, e := range a.Entradas {
		encabezado := fmtEntradaArbol(e.Modo, e.Nombre)
		datos = append(datos, encabezado...)
		datos = append(datos, e.HashBinario...)
	}
	return datos
}

func fmtEntradaArbol(modo string, nombre string) []byte {
	return []byte(modo + " " + nombre + "\000")
}

func CrearArbolDesdeDirectorio(rutaDir string, guardarBlob func([]byte) (string, error), guardarArbol func([]byte) (string, error)) (*Arbol, error) {
	entradas, err := leerDirectorio(rutaDir, guardarBlob, guardarArbol)
	if err != nil {
		return nil, err
	}
	return &Arbol{Entradas: entradas}, nil
}

func leerDirectorio(rutaDir string, guardarBlob func([]byte) (string, error), guardarArbol func([]byte) (string, error)) ([]EntradaArbol, error) {
	var entradas []EntradaArbol

	elementos, err := os.ReadDir(rutaDir)
	if err != nil {
		return nil, err
	}

	for _, elem := range elementos {
		nombre := elem.Name()
		if nombre == ".minigit" || nombre == ".git" {
			continue
		}

		rutaCompleta := filepath.Join(rutaDir, nombre)

		if elem.IsDir() {
			subArbol, err := CrearArbolDesdeDirectorio(rutaCompleta, guardarBlob, guardarArbol)
			if err != nil {
				return nil, err
			}

			datosArbol := subArbol.Serializar()
			hashArbol, err := guardarArbol(datosArbol)
			if err != nil {
				return nil, err
			}
			subArbol.Hash = hashArbol

			hashBin, err := hexStringABinario(hashArbol)
			if err != nil {
				return nil, fmt.Errorf("hash invalido para subarbol: %w", err)
			}

			entradas = append(entradas, EntradaArbol{
				Modo:        "40000",
				Nombre:      nombre,
				HashBinario: hashBin,
			})
		} else {
			contenido, err := os.ReadFile(rutaCompleta)
			if err != nil {
				return nil, err
			}

			hashBlob, err := guardarBlob(contenido)
			if err != nil {
				return nil, err
			}

			hashBin, err := hexStringABinario(hashBlob)
			if err != nil {
				return nil, fmt.Errorf("hash invalido para blob: %w", err)
			}

			entradas = append(entradas, EntradaArbol{
				Modo:        "100644",
				Nombre:      nombre,
				HashBinario: hashBin,
			})
		}
	}

	sort.Slice(entradas, func(i, j int) bool {
		return entradas[i].Nombre < entradas[j].Nombre
	})

	return entradas, nil
}

func hexStringABinario(hashHex string) ([]byte, error) {
	bin, err := hex.DecodeString(hashHex)
	if err != nil {
		return nil, fmt.Errorf("hash hex invalido '%s': %w", hashHex, err)
	}
	if len(bin) != sha256.Size {
		return nil, fmt.Errorf("hash de longitud incorrecta: %d, esperado %d", len(bin), sha256.Size)
	}
	return bin, nil
}
