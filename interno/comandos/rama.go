package comandos

import (
	"fmt"
	"io"

	"minigit/interno/referencias"
)

type ComandoRama struct {
	gestorRamas *referencias.GestorRamas
	resolvedor  *referencias.ResolvedorReferencias
}

func NuevoComandoRama(gestorRamas *referencias.GestorRamas, resolvedor *referencias.ResolvedorReferencias) *ComandoRama {
	return &ComandoRama{
		gestorRamas: gestorRamas,
		resolvedor:  resolvedor,
	}
}

func (c *ComandoRama) EjecutarListar(salida io.Writer) error {
	ramas, err := c.gestorRamas.Listar()
	if err != nil {
		return err
	}

	ramaActual, err := c.resolvedor.ObtenerRamaActual()
	if err != nil {
		return err
	}

	for _, nombre := range ramas {
		if nombre == ramaActual {
			fmt.Fprintf(salida, "* %s\n", nombre)
		} else {
			fmt.Fprintf(salida, "  %s\n", nombre)
		}
	}

	return nil
}

func (c *ComandoRama) EjecutarCrear(salida io.Writer, nombre string) error {
	hashCommit, err := c.resolvedor.ResolverCommitActual()
	if err != nil {
		return err
	}

	if err := c.gestorRamas.Crear(nombre, hashCommit); err != nil {
		return err
	}

	fmt.Fprintf(salida, "Rama '%s' creada en %s\n", nombre, hashCommit[:7])
	return nil
}
