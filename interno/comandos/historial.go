package comandos

import (
	"fmt"
	"io"

	"minigit/interno/historial"
)

type ComandoHistorial struct {
	consultor *historial.ConsultorHistorial
}

func NuevoComandoHistorial(consultor *historial.ConsultorHistorial) *ComandoHistorial {
	return &ComandoHistorial{consultor: consultor}
}

func (c *ComandoHistorial) Ejecutar(salida io.Writer) error {
	resumenes, err := c.consultor.ObtenerHistorial()
	if err != nil {
		return err
	}

	if len(resumenes) == 0 {
		fmt.Fprintln(salida, "No hay commits en el historial")
		return nil
	}

	for i, r := range resumenes {
		fmt.Fprintf(salida, "commit %s\n", r.Hash)
		fmt.Fprintf(salida, "autor: %s\n", r.Autor)
		fmt.Fprintf(salida, "fecha: %s\n", r.Fecha)
		fmt.Fprintf(salida, "\n%s\n", r.Mensaje)

		if i < len(resumenes)-1 {
			fmt.Fprintln(salida, "---")
		}
	}

	return nil
}
