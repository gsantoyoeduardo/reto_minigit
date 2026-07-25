package serializacion

import (
	"fmt"
	"strings"
	"time"

	"minigit/interno/objeto"
)

func SerializarCommit(c *objeto.Commit) []byte {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("arbol %s\n", c.ArbolHash))
	if c.PadreHash != "" {
		sb.WriteString(fmt.Sprintf("padre %s\n", c.PadreHash))
	}
	sb.WriteString(fmt.Sprintf("autor %s %s\n", c.Autor, c.Fecha.Format("2006-01-02 15:04:05 -0700")))
	sb.WriteString("\n")
	sb.WriteString(c.Mensaje)
	return []byte(sb.String())
}

func DeserializarCommit(datos []byte) (*objeto.Commit, error) {
	texto := string(datos)

	idxSep := strings.Index(texto, "\n\n")
	if idxSep == -1 {
		return nil, fmt.Errorf("formato de commit invalido: no se encontro separador de mensaje")
	}

	lineas := strings.Split(texto[:idxSep], "\n")
	mensaje := texto[idxSep+2:]

	if len(lineas) < 2 {
		return nil, fmt.Errorf("formato de commit invalido: faltan lineas de cabecera")
	}

	var arbolHash, padreHash, autor string
	var fecha time.Time

	lineaArbol := lineas[0]
	if !strings.HasPrefix(lineaArbol, "arbol ") {
		return nil, fmt.Errorf("formato de commit invalido: se esperaba 'arbol', se obtuvo %q", lineaArbol)
	}
	arbolHash = strings.TrimPrefix(lineaArbol, "arbol ")

	idxLinea := 1
	if strings.HasPrefix(lineas[idxLinea], "padre ") {
		padreHash = strings.TrimPrefix(lineas[idxLinea], "padre ")
		idxLinea++
	}

	lineaAutor := lineas[idxLinea]
	if !strings.HasPrefix(lineaAutor, "autor ") {
		return nil, fmt.Errorf("formato de commit invalido: se esperaba 'autor', se obtuvo %q", lineaAutor)
	}

	restoAutor := strings.TrimPrefix(lineaAutor, "autor ")

	idxEmailIni := strings.LastIndex(restoAutor, "<")
	idxEmailFin := strings.LastIndex(restoAutor, ">")
	if idxEmailIni == -1 || idxEmailFin == -1 || idxEmailFin <= idxEmailIni {
		return nil, fmt.Errorf("formato de autor invalido: %q", lineaAutor)
	}

	nombre := strings.TrimSpace(restoAutor[:idxEmailIni])
	email := strings.TrimSpace(restoAutor[idxEmailIni+1 : idxEmailFin])
	fechaStr := strings.TrimSpace(restoAutor[idxEmailFin+1:])

	autor = fmt.Sprintf("%s <%s>", nombre, email)

	var err error
	fecha, err = time.Parse("2006-01-02 15:04:05 -0700", fechaStr)
	if err != nil {
		return nil, fmt.Errorf("fecha invalida en commit: %q", fechaStr)
	}

	return &objeto.Commit{
		ArbolHash: arbolHash,
		PadreHash: padreHash,
		Autor:     autor,
		Fecha:     fecha,
		Mensaje:   mensaje,
	}, nil
}
