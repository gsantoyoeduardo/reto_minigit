package serializacion

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	"minigit/interno/dominio"
)

func LeerCabecera(datos []byte) (dominio.TipoObjeto, int, []byte, error) {
	idxNulo := bytes.IndexByte(datos, 0)
	if idxNulo == -1 {
		return "", 0, nil, fmt.Errorf("formato invalido: no se encontro el separador nulo")
	}

	cabecera := string(datos[:idxNulo])
	partes := strings.SplitN(cabecera, " ", 2)
	if len(partes) != 2 {
		return "", 0, nil, fmt.Errorf("formato de cabecera invalido: %q", cabecera)
	}

	tipoObj := dominio.TipoObjeto(partes[0])
	if err := tipoObj.Validar(); err != nil {
		return "", 0, nil, fmt.Errorf("tipo de objeto invalido en cabecera: %s", partes[0])
	}

	tam, err := strconv.Atoi(partes[1])
	if err != nil {
		return "", 0, nil, fmt.Errorf("tamaño invalido en cabecera: %s", partes[1])
	}
	if tam < 0 {
		return "", 0, nil, fmt.Errorf("tamaño negativo en cabecera: %d", tam)
	}

	contenidoLocal := datos[idxNulo+1:]
	if len(contenidoLocal) != tam {
		return tipoObj, tam, contenidoLocal, fmt.Errorf("tamaño declarado %d no coincide con los datos reales %d", tam, len(contenidoLocal))
	}

	return tipoObj, tam, contenidoLocal, nil
}
