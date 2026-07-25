package dominio

import (
	"encoding/hex"
	"fmt"
	"strings"
)

const LongitudHashHex = 64

type IdentificadorObjeto string

func NuevoIdentificadorObjeto(hashHex string) (IdentificadorObjeto, error) {
	hashHex = strings.TrimSpace(hashHex)
	if len(hashHex) != LongitudHashHex {
		return "", fmt.Errorf("hash invalido: longitud %d, se espera %d", len(hashHex), LongitudHashHex)
	}

	for _, c := range hashHex {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return "", fmt.Errorf("hash invalido: caracter no hexadecimal '%c' en %s", c, hashHex)
		}
	}

	return IdentificadorObjeto(hashHex), nil
}

func (id IdentificadorObjeto) HashHex() string {
	return string(id)
}

func (id IdentificadorObjeto) Corto() string {
	if len(id) >= 7 {
		return string(id)[:7]
	}
	return string(id)
}

func (id IdentificadorObjeto) DirectorioObjetos() string {
	return string(id)[:2]
}

func (id IdentificadorObjeto) NombreArchivo() string {
	return string(id)[2:]
}

func HexABinario(hashHex string) ([]byte, error) {
	hashHex = strings.TrimSpace(hashHex)
	if len(hashHex) != LongitudHashHex {
		return nil, fmt.Errorf("hash invalido para conversion: longitud %d", len(hashHex))
	}
	bin, err := hex.DecodeString(hashHex)
	if err != nil {
		return nil, fmt.Errorf("hash invalido: %w", err)
	}
	return bin, nil
}

func BinarioAHex(bin []byte) string {
	return hex.EncodeToString(bin)
}
