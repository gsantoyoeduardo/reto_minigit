package comandos

import (
	"fmt"
	"io"

	"minigit/interno/restauracion"
)

type ComandoCambiarRama struct {
	servicioCambio *restauracion.ServicioCambioRama
}

func NuevoComandoCambiarRama(servicio *restauracion.ServicioCambioRama) *ComandoCambiarRama {
	return &ComandoCambiarRama{servicioCambio: servicio}
}

func (c *ComandoCambiarRama) Ejecutar(salida io.Writer, nombreRama string) error {
	if err := c.servicioCambio.CambiarARama(nombreRama); err != nil {
		return err
	}

	fmt.Fprintf(salida, "Cambiado a rama '%s'\n", nombreRama)
	return nil
}
