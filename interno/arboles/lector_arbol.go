package arboles

import (
	"encoding/hex"
	"fmt"
	"strings"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/objeto"
	"minigit/interno/serializacion"
)

type LectorArbol struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoLectorArbol(almacen *almacenamiento.AlmacenObjetos) *LectorArbol {
	return &LectorArbol{almacen: almacen}
}

func (l *LectorArbol) LeerEntradas(hashArbol string) ([]objeto.EntradaArbol, error) {
	tipo, contenido, err := l.almacen.Leer(hashArbol)
	if err != nil {
		return nil, err
	}
	if tipo != dominio.TipoArbol {
		return nil, fmt.Errorf("el objeto %s es de tipo %s, se esperaba tree", hashArbol[:7], tipo)
	}

	return serializacion.DeserializarArbol(contenido)
}

func (l *LectorArbol) Listar(hashArbol string) (string, error) {
	entradas, err := l.LeerEntradas(hashArbol)
	if err != nil {
		return "", err
	}

	var resultado strings.Builder
	for _, e := range entradas {
		hashHex := hex.EncodeToString(e.HashBinario)
		tipoEntrada := "blob"
		if e.Modo == "40000" {
			tipoEntrada = "tree"
		}
		resultado.WriteString(fmt.Sprintf("%s %s %s\t%s\n", e.Modo, tipoEntrada, hashHex, e.Nombre))
	}

	return resultado.String(), nil
}

func (l *LectorArbol) ListarRecursivo(hashArbol string, prefijo string) (string, error) {
	entradas, err := l.LeerEntradas(hashArbol)
	if err != nil {
		return "", err
	}

	var resultado strings.Builder
	for _, e := range entradas {
		hashHex := hex.EncodeToString(e.HashBinario)
		tipoEntrada := "blob"
		if e.Modo == "40000" {
			tipoEntrada = "tree"
		}
		resultado.WriteString(fmt.Sprintf("%s%s %s %s\t%s\n", prefijo, e.Modo, tipoEntrada, hashHex, e.Nombre))

		if e.Modo == "40000" {
			subResultado, err := l.ListarRecursivo(hashHex, prefijo+"  ")
			if err != nil {
				return "", fmt.Errorf("error listando subarbol '%s': %w", e.Nombre, err)
			}
			resultado.WriteString(subResultado)
		}
	}

	return resultado.String(), nil
}
