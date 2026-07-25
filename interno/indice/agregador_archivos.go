package indice

import (
	"fmt"
	"path/filepath"
	"strings"

	"minigit/interno/dominio"
	"minigit/interno/repositorio"
)

type AgregadorArchivos struct {
	repo *repositorio.EstructuraRepositorio
}

func NuevoAgregadorArchivos() (*AgregadorArchivos, error) {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return nil, err
	}
	return &AgregadorArchivos{repo: repo}, nil
}

func (ag *AgregadorArchivos) validarRuta(rutaRelativa string) error {
	if filepath.IsAbs(rutaRelativa) {
		return dominio.ErrRutaFueraRepositorio
	}

	partes := strings.Split(filepath.ToSlash(rutaRelativa), "/")
	for _, p := range partes {
		if p == ".." {
			return dominio.ErrRutaFueraRepositorio
		}
	}

	normalizada := filepath.ToSlash(rutaRelativa)
	if normalizada == ".minigit" || strings.HasPrefix(normalizada, ".minigit/") {
		return fmt.Errorf("no se pueden agregar archivos dentro de .minigit")
	}

	return nil
}

func (ag *AgregadorArchivos) AgregarArchivo(rutaRelativa string, hashBlob string) error {
	if err := ag.validarRuta(rutaRelativa); err != nil {
		return err
	}

	indice, err := CargarIndice()
	if err != nil {
		return err
	}

	indice.Agregar(hashBlob, rutaRelativa)

	return indice.Guardar()
}

func (ag *AgregadorArchivos) AgregarDirectorio(rutaRelativa string, hashes map[string]string) error {
	if err := ag.validarRuta(rutaRelativa); err != nil {
		return err
	}

	indice, err := CargarIndice()
	if err != nil {
		return err
	}

	for nombreArchivo, hash := range hashes {
		rutaCompleta := filepath.Join(rutaRelativa, nombreArchivo)
		if err := ag.validarRuta(rutaCompleta); err != nil {
			return err
		}
		indice.Agregar(hash, rutaCompleta)
	}

	return indice.Guardar()
}
