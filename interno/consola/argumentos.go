package consola

import (
	"fmt"
	"io"
	"strings"
)

func (a *Aplicacion) Ejecutar(args []string, salida io.Writer, errSalida io.Writer) error {
	if len(args) == 0 {
		MostrarUso(salida)
		return nil
	}

	switch args[0] {
	case "init":
		return a.inicializarComando.Ejecutar(salida)

	case "hash-objeto", "hash-object":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return fmt.Errorf("uso: minigit hash-objeto <archivo>")
		}
		return a.crearObjeto.Ejecutar(salida, args[1])

	case "cat-archivo", "cat-file":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 3 {
			return fmt.Errorf("uso: minigit cat-archivo <-t|-p> <hash>")
		}
		mostrarTipo := false
		mostrarContenido := false
		for _, op := range args[1 : len(args)-1] {
			switch op {
			case "-t":
				mostrarTipo = true
			case "-p":
				mostrarContenido = true
			}
		}
		hash := args[len(args)-1]
		return a.mostrarObjeto.Ejecutar(salida, hash, mostrarTipo, mostrarContenido)

	case "escribir-arbol", "write-tree":
		if err := a.inicializar(); err != nil {
			return err
		}
		return a.escribirArbol.Ejecutar(salida)

	case "listar-arbol", "ls-tree":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return fmt.Errorf("uso: minigit listar-arbol <hash>")
		}
		recursivo := false
		for _, arg := range args[1 : len(args)-1] {
			if arg == "-r" {
				recursivo = true
			}
		}
		hash := args[len(args)-1]
		return a.listarArbol.Ejecutar(salida, hash, recursivo)

	case "agregar", "add":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return fmt.Errorf("uso: minigit agregar <archivo> [archivo...]")
		}
		return a.agregar.Ejecutar(salida, args[1:])

	case "confirmar", "commit":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return fmt.Errorf("uso: minigit confirmar <mensaje>")
		}
		mensaje := strings.Join(args[1:], " ")
		return a.confirmar.Ejecutar(salida, mensaje)

	case "historial", "log":
		if err := a.inicializar(); err != nil {
			return err
		}
		return a.historial.Ejecutar(salida)

	case "estado", "status":
		if err := a.inicializar(); err != nil {
			return err
		}
		return a.estado.Ejecutar(salida)

	case "rama", "branch":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return a.rama.EjecutarListar(salida)
		}
		return a.rama.EjecutarCrear(salida, args[1])

	case "cambiar-rama", "checkout":
		if err := a.inicializar(); err != nil {
			return err
		}
		if len(args) < 2 {
			return fmt.Errorf("uso: minigit cambiar-rama <nombre>")
		}
		return a.cambiarRama.Ejecutar(salida, args[1])

	default:
		return fmt.Errorf("comando desconocido: %s", args[0])
	}
}
