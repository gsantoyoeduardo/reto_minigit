package repositorio

import (
	"fmt"
	"minigit/interno/dominio"
	"os"
	"path/filepath"
)

func InicializarRepositorio() (*EstructuraRepositorio, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	rutaMinigit := filepath.Join(dir, NombreDirectorioMinigit)

	if _, err := os.Stat(rutaMinigit); err == nil {
		return nil, fmt.Errorf("%w en %s", dominio.ErrRepositorioExistente, rutaMinigit)
	}

	est := &EstructuraRepositorio{
		RutaMinigit: rutaMinigit,
		Raiz:        dir,
	}

	directorios := []string{
		est.RutaObjetos(),
		est.RutaRefs(),
		est.RutaRefsHeads(),
	}

	for _, d := range directorios {
		if err := os.MkdirAll(d, 0755); err != nil {
			return nil, fmt.Errorf("no se pudo crear %s: %w", d, err)
		}
	}

	contenidoHEAD := "ref: refs/heads/main\n"
	if err := os.WriteFile(est.RutaHEAD(), []byte(contenidoHEAD), 0644); err != nil {
		return nil, fmt.Errorf("no se pudo crear HEAD: %w", err)
	}

	if _, err := os.Create(est.RutaIndice()); err != nil {
		return nil, fmt.Errorf("no se pudo crear indice: %w", err)
	}

	config := "[nucleo]\n\tversion = 1\n\tformatoObjetos = sha256\n"
	if err := os.WriteFile(est.RutaConfig(), []byte(config), 0644); err != nil {
		return nil, fmt.Errorf("no se pudo crear config: %w", err)
	}

	return est, nil
}
