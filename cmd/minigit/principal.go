package main

import (
	"fmt"
	"os"

	"minigit/interno/consola"
)

func main() {
	aplicacion := consola.NuevaAplicacion()

	if err := aplicacion.Ejecutar(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
