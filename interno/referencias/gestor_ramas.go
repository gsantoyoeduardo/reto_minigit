package referencias

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"minigit/interno/dominio"
	"minigit/interno/repositorio"
)

type GestorRamas struct {
	repo *repositorio.EstructuraRepositorio
}

var nombreRamaRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_\-.]*$`)

func NuevoGestorRamas() (*GestorRamas, error) {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return nil, err
	}
	return &GestorRamas{repo: repo}, nil
}

func (g *GestorRamas) validarNombre(nombre string) error {
	if nombre == "" {
		return dominio.ErrNombreRamaInvalido
	}
	if strings.Contains(nombre, "/") {
		return dominio.ErrNombreRamaInvalido
	}
	if strings.Contains(nombre, " ") {
		return dominio.ErrNombreRamaInvalido
	}
	if !nombreRamaRegex.MatchString(nombre) {
		return dominio.ErrNombreRamaInvalido
	}
	return nil
}

func (g *GestorRamas) rutaRama(nombre string) string {
	return filepath.Join(g.repo.RutaRefsHeads(), nombre)
}

func (g *GestorRamas) Crear(nombre string, hashCommit string) error {
	if err := g.validarNombre(nombre); err != nil {
		return err
	}
	if g.Existe(nombre) {
		return dominio.ErrRamaExistente
	}
	if err := os.MkdirAll(g.repo.RutaRefsHeads(), 0755); err != nil {
		return err
	}
	return escrituraAtomica(g.rutaRama(nombre), hashCommit+"\n")
}

func (g *GestorRamas) Eliminar(nombre string) error {
	if !g.Existe(nombre) {
		return dominio.ErrRamaNoEncontrada
	}
	ramaActual, err := g.ramaActual()
	if err != nil {
		return err
	}
	if ramaActual == nombre {
		return dominio.ErrNombreRamaInvalido
	}
	return os.Remove(g.rutaRama(nombre))
}

func (g *GestorRamas) Listar() ([]string, error) {
	entradas, err := os.ReadDir(g.repo.RutaRefsHeads())
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	ramas := make([]string, 0, len(entradas))
	for _, entrada := range entradas {
		if !entrada.IsDir() {
			ramas = append(ramas, entrada.Name())
		}
	}
	return ramas, nil
}

func (g *GestorRamas) Existe(nombre string) bool {
	_, err := os.Stat(g.rutaRama(nombre))
	return err == nil
}

func (g *GestorRamas) Leer(nombre string) (string, error) {
	if !g.Existe(nombre) {
		return "", dominio.ErrRamaNoEncontrada
	}
	contenido, err := os.ReadFile(g.rutaRama(nombre))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(contenido)), nil
}

func (g *GestorRamas) ramaActual() (string, error) {
	contenido, err := os.ReadFile(g.repo.RutaHEAD())
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	ref := strings.TrimSpace(string(contenido))
	if strings.HasPrefix(ref, "ref: refs/heads/") {
		return strings.TrimPrefix(ref, "ref: refs/heads/"), nil
	}
	return "", nil
}
