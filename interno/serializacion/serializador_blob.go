package serializacion

import (
	"fmt"

	"minigit/interno/dominio"
)

func SerializarBlob(contenido []byte) []byte {
	encabezado := fmt.Sprintf("blob %d\x00", len(contenido))
	datos := make([]byte, len(encabezado)+len(contenido))
	copy(datos, encabezado)
	copy(datos[len(encabezado):], contenido)
	return datos
}

func DeserializarBlob(datos []byte) ([]byte, error) {
	tipo, _, contenido, err := LeerCabecera(datos)
	if err != nil {
		return nil, err
	}
	if tipo != dominio.TipoBlob {
		return nil, fmt.Errorf("tipo inesperado: %s, se esperaba blob", tipo)
	}
	return contenido, nil
}
