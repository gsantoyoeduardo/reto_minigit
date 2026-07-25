package almacenamiento

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

type CalculadorHash struct{}

func (c *CalculadorHash) Calcular(datos []byte) string {
	return CalcularHash(datos)
}

func CalcularHash(datos []byte) string {
	hash := sha256.Sum256(datos)
	return hex.EncodeToString(hash[:])
}

func CalcularHashBlob(contenido []byte) string {
	encabezado := fmt.Sprintf("blob %d\x00", len(contenido))
	datos := append([]byte(encabezado), contenido...)
	return CalcularHash(datos)
}

func VerificarHash(datos []byte, hashEsperado string) bool {
	hashCalculado := CalcularHash(datos)
	return hashCalculado == hashEsperado
}
