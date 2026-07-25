package repositorio

import (
	"minigit/interno/dominio"
	"os"
	"path/filepath"
)

const NombreDirectorioMinigit = ".minigit"

func LocalizarRepositorio() (*EstructuraRepositorio, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	for {
		ruta := filepath.Join(dir, NombreDirectorioMinigit)
		info, err := os.Stat(ruta)
		if err == nil && info.IsDir() {
			return &EstructuraRepositorio{
				RutaMinigit: ruta,
				Raiz:        dir,
			}, nil
		}

		padre := filepath.Dir(dir)
		if padre == dir {
			return nil, dominio.ErrNoEsRepositorio
		}
		dir = padre
	}
}

func EsRepositorio(ruta string) bool {
	rutaMinigit := filepath.Join(ruta, NombreDirectorioMinigit)
	info, err := os.Stat(rutaMinigit)
	return err == nil && info.IsDir()
}
