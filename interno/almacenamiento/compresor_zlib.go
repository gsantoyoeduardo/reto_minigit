package almacenamiento

import (
	"bytes"
	"compress/zlib"
	"io"
)

type CompresorZlib struct{}

func (c *CompresorZlib) Comprimir(datos []byte) ([]byte, error) {
	return Comprimir(datos)
}

func (c *CompresorZlib) Descomprimir(datos []byte) ([]byte, error) {
	return Descomprimir(datos)
}

func Comprimir(datos []byte) ([]byte, error) {
	var buf bytes.Buffer
	escritor := zlib.NewWriter(&buf)
	if _, err := escritor.Write(datos); err != nil {
		return nil, err
	}
	if err := escritor.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func Descomprimir(datos []byte) ([]byte, error) {
	lector, err := zlib.NewReader(bytes.NewReader(datos))
	if err != nil {
		return nil, err
	}
	defer lector.Close()

	resultado, err := io.ReadAll(lector)
	if err != nil {
		return nil, err
	}
	return resultado, nil
}
