package consola

import (
	"fmt"
	"io"
)

func MostrarUso(salida io.Writer) {
	fmt.Fprintln(salida, "uso: minigit <comando> [argumentos]")
	fmt.Fprintln(salida)
	fmt.Fprintln(salida, "comandos:")
	fmt.Fprintln(salida, "  init                                   crea un repositorio minigit vacio")
	fmt.Fprintln(salida, "  hash-objeto | hash-object <archivo>    calcula el hash de un archivo y lo almacena")
	fmt.Fprintln(salida, "  cat-archivo | cat-file <-t|-p> <hash>  muestra el tipo (-t) o contenido (-p) de un objeto")
	fmt.Fprintln(salida, "  escribir-arbol | write-tree            crea un tree desde el directorio actual")
	fmt.Fprintln(salida, "  listar-arbol | ls-tree <hash>          muestra las entradas de un tree")
	fmt.Fprintln(salida, "  agregar | add <archivo> [archivo...]   agrega archivos al area de staging")
	fmt.Fprintln(salida, "  confirmar | commit <mensaje>           crea una confirmacion con los archivos en staging")
	fmt.Fprintln(salida, "  historial | log                        muestra el historial de confirmaciones")
	fmt.Fprintln(salida, "  estado | status                        muestra el estado del repositorio")
	fmt.Fprintln(salida, "  rama | branch [nombre]                 lista ramas o crea una nueva")
	fmt.Fprintln(salida, "  cambiar-rama | checkout <nombre>        cambia a otra rama")
}
