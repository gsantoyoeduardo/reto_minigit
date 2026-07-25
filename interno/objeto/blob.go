package objeto

type Blob struct {
	Hash      string
	Contenido []byte
}

func CrearBlob(contenido []byte) *Blob {
	return &Blob{Contenido: contenido}
}

func CrearBlobDesdeArchivo(rutaArchivo string, leerArchivo func(string) ([]byte, error)) (*Blob, error) {
	contenido, err := leerArchivo(rutaArchivo)
	if err != nil {
		return nil, err
	}
	return &Blob{Contenido: contenido}, nil
}
