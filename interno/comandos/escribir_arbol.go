package comandos

import (
	"fmt"
	"io"

	"minigit/interno/arboles"
)

type ComandoEscribirArbol struct {
	constructor *arboles.ConstructorArbol
}

func NuevoComandoEscribirArbol(constructor *arboles.ConstructorArbol) *ComandoEscribirArbol {
	return &ComandoEscribirArbol{constructor: constructor}
}

func (c *ComandoEscribirArbol) Ejecutar(salida io.Writer) error {
	hash, err := c.constructor.ConstruirDesdeDirectorio(".")
	if err != nil {
		return err
	}

	fmt.Fprintln(salida, hash)
	return nil
}
