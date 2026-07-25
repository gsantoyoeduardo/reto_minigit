package comandos

import (
	"fmt"
	"io"
	"os"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
)

type ComandoCrearObjeto struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoComandoCrearObjeto(almacen *almacenamiento.AlmacenObjetos) *ComandoCrearObjeto {
	return &ComandoCrearObjeto{almacen: almacen}
}

func (c *ComandoCrearObjeto) Ejecutar(salida io.Writer, rutaArchivo string) error {
	contenido, err := os.ReadFile(rutaArchivo)
	if err != nil {
		return err
	}

	hash, err := c.almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		return err
	}

	fmt.Fprintln(salida, hash)
	return nil
}
