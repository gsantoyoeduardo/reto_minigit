package comandos

import (
	"fmt"
	"io"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/indice"
	"minigit/interno/referencias"
)

type ComandoConfirmar struct {
	almacen      *almacenamiento.AlmacenObjetos
	lectorCommit *commits.LectorCommit
	gestorHEAD   *referencias.GestorHEAD
}

func NuevoComandoConfirmar(
	almacen *almacenamiento.AlmacenObjetos,
	lectorCommit *commits.LectorCommit,
	gestorHEAD *referencias.GestorHEAD,
) *ComandoConfirmar {
	return &ComandoConfirmar{
		almacen:      almacen,
		lectorCommit: lectorCommit,
		gestorHEAD:   gestorHEAD,
	}
}

func (c *ComandoConfirmar) Ejecutar(salida io.Writer, mensaje string) error {
	ind, err := indice.CargarIndice()
	if err != nil {
		return err
	}

	if len(ind.Entradas) == 0 {
		return fmt.Errorf("no hay cambios preparados para commit")
	}

	constructor := arboles.NuevoConstructorArbol(c.almacen)
	hashArbol, err := constructor.ConstruirDesdeIndice(ind)
	if err != nil {
		return err
	}

	hashPadre, errPadre := c.gestorHEAD.Resolver()

	creador := commits.NuevoCreadorCommit(c.almacen)
	var hashCommit string

	if errPadre != nil {
		hashCommit, err = creador.Crear(hashArbol, mensaje)
	} else {
		hashCommit, err = creador.CrearConPadre(hashArbol, hashPadre, mensaje)
	}

	if err != nil {
		return err
	}

	if err := c.gestorHEAD.Escribir(hashCommit); err != nil {
		return err
	}

	fmt.Fprintf(salida, "[%s] %s\n", hashCommit[:7], mensaje)
	return nil
}
