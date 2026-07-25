package referencias

import (
	"os"
	"path/filepath"
	"strings"

	"minigit/interno/dominio"
	"minigit/interno/repositorio"
)

type GestorHEAD struct {
	repo *repositorio.EstructuraRepositorio
}

func NuevoGestorHEAD() (*GestorHEAD, error) {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return nil, err
	}
	return &GestorHEAD{repo: repo}, nil
}

func (g *GestorHEAD) Leer() (string, error) {
	contenido, err := os.ReadFile(g.repo.RutaHEAD())
	if err != nil {
		if os.IsNotExist(err) {
			return "", dominio.ErrReferenciaNoEncontrada
		}
		return "", err
	}
	return strings.TrimSpace(string(contenido)), nil
}

func (g *GestorHEAD) Resolver() (string, error) {
	ref, err := g.Leer()
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(ref, "ref: ") {
		refSimbolica := strings.TrimPrefix(ref, "ref: ")
		rutaRef := filepath.Join(g.repo.RutaMinigit, refSimbolica)
		contenido, err := os.ReadFile(rutaRef)
		if err != nil {
			if os.IsNotExist(err) {
				return "", dominio.ErrReferenciaNoEncontrada
			}
			return "", err
		}
		return strings.TrimSpace(string(contenido)), nil
	}
	return ref, nil
}

func (g *GestorHEAD) Escribir(hashCommit string) error {
	ref, err := g.Leer()
	if err != nil {
		return err
	}
	if strings.HasPrefix(ref, "ref: ") {
		refSimbolica := strings.TrimPrefix(ref, "ref: ")
		rutaRef := filepath.Join(g.repo.RutaMinigit, refSimbolica)
		return escrituraAtomica(rutaRef, hashCommit+"\n")
	}
	return escrituraAtomica(g.repo.RutaHEAD(), hashCommit+"\n")
}

func (g *GestorHEAD) ApuntarARama(nombreRama string) error {
	contenido := "ref: refs/heads/" + nombreRama + "\n"
	return escrituraAtomica(g.repo.RutaHEAD(), contenido)
}

func escrituraAtomica(ruta string, contenido string) error {
	tmp := ruta + ".tmp"
	if err := os.WriteFile(tmp, []byte(contenido), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, ruta)
}
