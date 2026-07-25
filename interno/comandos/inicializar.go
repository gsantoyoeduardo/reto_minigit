package comandos

import (
	"fmt"
	"io"

	"minigit/interno/repositorio"
)

type ComandoInicializar struct{}

func (c *ComandoInicializar) Ejecutar(salida io.Writer) error {
	repo, err := repositorio.InicializarRepositorio()
	if err != nil {
		return err
	}

	fmt.Fprintf(salida, "Repositorio minigit inicializado en %s\n", repo.RutaMinigit)
	return nil
}
