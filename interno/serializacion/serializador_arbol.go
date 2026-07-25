package serializacion

import (
	"bytes"
	"fmt"

	"minigit/interno/objeto"
)

func SerializarArbol(entradas []objeto.EntradaArbol) []byte {
	var buf bytes.Buffer
	for _, e := range entradas {
		buf.WriteString(e.Modo)
		buf.WriteByte(' ')
		buf.WriteString(e.Nombre)
		buf.WriteByte(0)
		buf.Write(e.HashBinario)
	}
	return buf.Bytes()
}

func DeserializarArbol(datos []byte) ([]objeto.EntradaArbol, error) {
	var entradas []objeto.EntradaArbol
	restante := datos

	for len(restante) > 0 {
		idxNulo := bytes.IndexByte(restante, 0)
		if idxNulo == -1 {
			return nil, fmt.Errorf("formato de arbol invalido: no se encontro el separador nulo")
		}

		encabezado := string(restante[:idxNulo])
		idxEspacio := bytes.IndexByte(restante[:idxNulo], ' ')
		if idxEspacio == -1 {
			return nil, fmt.Errorf("formato de entrada de arbol invalido: %q", encabezado)
		}

		modo := string(restante[:idxEspacio])
		nombre := string(restante[idxEspacio+1 : idxNulo])

		inicioHash := idxNulo + 1
		if len(restante) < inicioHash+32 {
			return nil, fmt.Errorf("datos insuficientes para hash binario en entrada '%s'", nombre)
		}

		hashBinario := make([]byte, 32)
		copy(hashBinario, restante[inicioHash:inicioHash+32])

		entradas = append(entradas, objeto.EntradaArbol{
			Modo:        modo,
			Nombre:      nombre,
			HashBinario: hashBinario,
		})

		restante = restante[inicioHash+32:]
	}

	return entradas, nil
}
