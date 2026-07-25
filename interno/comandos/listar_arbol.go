package comandos

import (
	"fmt"
	"io"

	"minigit/interno/arboles"
)

type ComandoListarArbol struct {
	lectorArbol *arboles.LectorArbol
}

func NuevoComandoListarArbol(lector *arboles.LectorArbol) *ComandoListarArbol {
	return &ComandoListarArbol{lectorArbol: lector}
}

func (c *ComandoListarArbol) Ejecutar(salida io.Writer, hash string, recursivo bool) error {
	var resultado string
	var err error

	if recursivo {
		resultado, err = c.lectorArbol.ListarRecursivo(hash, "")
	} else {
		resultado, err = c.lectorArbol.Listar(hash)
	}

	if err != nil {
		return err
	}

	fmt.Fprint(salida, resultado)
	return nil
}
