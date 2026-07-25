package almacenamiento

import (
	"fmt"
	"os"
	"path/filepath"

	"minigit/interno/dominio"
)

type AlmacenObjetos struct {
	rutaRepo string
}

func NuevoAlmacenObjetos() (*AlmacenObjetos, error) {
	rutaRepo, err := encontrarRepositorio()
	if err != nil {
		return nil, err
	}
	return &AlmacenObjetos{rutaRepo: rutaRepo}, nil
}

func encontrarRepositorio() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		ruta := filepath.Join(dir, ".minigit")
		info, err := os.Stat(ruta)
		if err == nil && info.IsDir() {
			return ruta, nil
		}
		padre := filepath.Dir(dir)
		if padre == dir {
			return "", fmt.Errorf("no se encontro un repositorio minigit")
		}
		dir = padre
	}
}

func (a *AlmacenObjetos) Guardar(tipo dominio.TipoObjeto, contenido []byte) (string, error) {
	encabezado := fmt.Sprintf("%s %d\x00", tipo, len(contenido))
	datos := append([]byte(encabezado), contenido...)

	hash := CalcularHash(datos)

	dirObjetos := filepath.Join(a.rutaRepo, "objects", hash[:2])
	if err := os.MkdirAll(dirObjetos, 0755); err != nil {
		return "", err
	}

	rutaObjeto := filepath.Join(dirObjetos, hash[2:])
	if _, err := os.Stat(rutaObjeto); err == nil {
		return hash, nil
	}

	comprimido, err := Comprimir(datos)
	if err != nil {
		return "", err
	}

	return hash, os.WriteFile(rutaObjeto, comprimido, 0644)
}

func hashCorto(hash string) string {
	if len(hash) >= 7 {
		return hash[:7]
	}
	return hash
}

func (a *AlmacenObjetos) Leer(hash string) (dominio.TipoObjeto, []byte, error) {
	if len(hash) < 7 {
		return "", nil, fmt.Errorf("hash demasiado corto: %s", hash)
	}

	rutaObjeto := filepath.Join(a.rutaRepo, "objects", hash[:2], hash[2:])
	comprimido, err := os.ReadFile(rutaObjeto)
	if err != nil {
		return "", nil, fmt.Errorf("%w: objeto %s no encontrado", dominio.ErrObjetoNoEncontrado, hashCorto(hash))
	}

	datos, err := Descomprimir(comprimido)
	if err != nil {
		return "", nil, fmt.Errorf("error al descomprimir objeto %s: %w", hashCorto(hash), err)
	}

	hashCalculado := CalcularHash(datos)
	if len(hash) == 64 && hashCalculado != hash {
		return "", nil, fmt.Errorf("%w: hash %s (calculado %s)", dominio.ErrHashNoCoincide, hashCorto(hash), hashCorto(hashCalculado))
	}

	indiceNulo := -1
	for i, b := range datos {
		if b == 0 {
			indiceNulo = i
			break
		}
	}
	if indiceNulo == -1 {
		return "", nil, fmt.Errorf("formato de objeto invalido: no se encontro separador nulo")
	}

	cabecera := string(datos[:indiceNulo])
	contenido := datos[indiceNulo+1:]

	espacio := -1
	for i, c := range cabecera {
		if c == ' ' {
			espacio = i
			break
		}
	}
	if espacio == -1 {
		return "", nil, fmt.Errorf("encabezado de objeto invalido: %s", cabecera)
	}

	tipo := dominio.TipoObjeto(cabecera[:espacio])
	if err := tipo.Validar(); err != nil {
		return "", nil, err
	}

	return tipo, contenido, nil
}

func (a *AlmacenObjetos) Existe(hash string) bool {
	if len(hash) < 7 {
		return false
	}
	rutaObjeto := filepath.Join(a.rutaRepo, "objects", hash[:2], hash[2:])
	_, err := os.Stat(rutaObjeto)
	return err == nil
}
