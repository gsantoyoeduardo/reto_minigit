package comandos

import (
	"fmt"
	"io"

	"minigit/interno/estado"
)

type ComandoEstado struct {
	calculador *estado.CalculadorEstado
}

func NuevoComandoEstado(calculador *estado.CalculadorEstado) *ComandoEstado {
	return &ComandoEstado{calculador: calculador}
}

func (c *ComandoEstado) Ejecutar(salida io.Writer) error {
	estados, err := c.calculador.Calcular()
	if err != nil {
		return err
	}

	var preparados, noPreparados []estado.ResultadoEstado
	for _, e := range estados {
		switch e.Estado {
		case estado.NuevoPreparado, estado.ModificadoPreparado, estado.EliminadoPreparado:
			preparados = append(preparados, e)
		case estado.NuevoNoPreparado, estado.ModificadoNoPreparado, estado.EliminadoNoPreparado:
			noPreparados = append(noPreparados, e)
		}
	}

	if len(preparados) > 0 {
		fmt.Fprintln(salida, "Cambios preparados para commit:")
		for _, e := range preparados {
			fmt.Fprintf(salida, "  %s: %s\n", e.Estado, e.Ruta)
		}
		fmt.Fprintln(salida)
	}

	if len(noPreparados) > 0 {
		fmt.Fprintln(salida, "Cambios no preparados:")
		for _, e := range noPreparados {
			fmt.Fprintf(salida, "  %s: %s\n", e.Estado, e.Ruta)
		}
		fmt.Fprintln(salida)
	}

	if len(preparados) == 0 && len(noPreparados) == 0 {
		fmt.Fprintln(salida, "Directorio de trabajo limpio")
	}

	return nil
}
