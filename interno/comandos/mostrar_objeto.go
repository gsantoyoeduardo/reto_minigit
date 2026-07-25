package comandos

import (
	"fmt"
	"io"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/serializacion"
)

type ComandoMostrarObjeto struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoComandoMostrarObjeto(almacen *almacenamiento.AlmacenObjetos) *ComandoMostrarObjeto {
	return &ComandoMostrarObjeto{almacen: almacen}
}

func (c *ComandoMostrarObjeto) Ejecutar(salida io.Writer, hash string, mostrarTipo bool, mostrarContenido bool) error {
	tipo, contenido, err := c.almacen.Leer(hash)
	if err != nil {
		return err
	}

	if mostrarTipo {
		fmt.Fprintf(salida, "tipo: %s\n", tipo)
	}

	if mostrarContenido {
		switch tipo {
		case dominio.TipoBlob:
			fmt.Fprint(salida, string(contenido))
		case dominio.TipoArbol:
			entradas, err := serializacion.DeserializarArbol(contenido)
			if err != nil {
				return err
			}
			fmt.Fprintf(salida, "Arbol con %d entradas:\n", len(entradas))
			for _, e := range entradas {
				tipoEntrada := "blob"
				if e.Modo == "40000" {
					tipoEntrada = "tree"
				}
				fmt.Fprintf(salida, "  %s %s %s\n", e.Modo, tipoEntrada, e.Nombre)
			}
		case dominio.TipoCommit:
			commit, err := serializacion.DeserializarCommit(contenido)
			if err != nil {
				return err
			}
			fmt.Fprintf(salida, "arbol: %s\n", commit.ArbolHash)
			if commit.PadreHash != "" {
				fmt.Fprintf(salida, "padre: %s\n", commit.PadreHash)
			}
			fmt.Fprintf(salida, "autor: %s\n", commit.Autor)
			fmt.Fprintf(salida, "fecha: %s\n", commit.Fecha.Format("2006-01-02 15:04:05"))
			fmt.Fprintf(salida, "\n%s\n", commit.Mensaje)
		}
	}

	return nil
}
