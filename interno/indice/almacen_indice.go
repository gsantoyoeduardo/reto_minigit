package indice

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"

	"minigit/interno/dominio"
	"minigit/interno/repositorio"
)

type EntradaIndice struct {
	Hash string
	Ruta string
}

type Indice struct {
	Entradas []EntradaIndice
}

func CargarIndice() (*Indice, error) {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return nil, err
	}

	ruta := repo.RutaIndice()

	indice := &Indice{}

	archivo, err := os.Open(ruta)
	if os.IsNotExist(err) {
		return indice, nil
	}
	if err != nil {
		return nil, err
	}
	defer archivo.Close()

	lector := bufio.NewScanner(archivo)
	for lector.Scan() {
		linea := lector.Text()
		partes := strings.SplitN(linea, " ", 2)
		if len(partes) != 2 {
			continue
		}
		indice.Entradas = append(indice.Entradas, EntradaIndice{
			Hash: partes[0],
			Ruta: partes[1],
		})
	}

	if err := lector.Err(); err != nil {
		return nil, fmt.Errorf("%w: %v", dominio.ErrIndiceCorrupto, err)
	}

	return indice, nil
}

func (i *Indice) Guardar() error {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return err
	}

	ruta := repo.RutaIndice()
	rutaTemp := ruta + "_temp"

	sort.Slice(i.Entradas, func(a, b int) bool {
		return i.Entradas[a].Ruta < i.Entradas[b].Ruta
	})

	archivo, err := os.Create(rutaTemp)
	if err != nil {
		return err
	}

	for _, e := range i.Entradas {
		if _, err := fmt.Fprintf(archivo, "%s %s\n", e.Hash, e.Ruta); err != nil {
			archivo.Close()
			return err
		}
	}

	if err := archivo.Close(); err != nil {
		return err
	}

	if err := os.Rename(rutaTemp, ruta); err != nil {
		return err
	}

	return nil
}

func (i *Indice) Agregar(hash string, ruta string) {
	for idx, entrada := range i.Entradas {
		if entrada.Ruta == ruta {
			i.Entradas[idx].Hash = hash
			return
		}
	}
	i.Entradas = append(i.Entradas, EntradaIndice{Hash: hash, Ruta: ruta})
}

func (i *Indice) Eliminar(ruta string) {
	for idx, entrada := range i.Entradas {
		if entrada.Ruta == ruta {
			i.Entradas = append(i.Entradas[:idx], i.Entradas[idx+1:]...)
			return
		}
	}
}

func (i *Indice) ObtenerHash(ruta string) string {
	for _, entrada := range i.Entradas {
		if entrada.Ruta == ruta {
			return entrada.Hash
		}
	}
	return ""
}

func (i *Indice) Contar() int {
	return len(i.Entradas)
}

func (i *Indice) Rutas() []string {
	rutas := make([]string, len(i.Entradas))
	for idx, entrada := range i.Entradas {
		rutas[idx] = entrada.Ruta
	}
	return rutas
}
