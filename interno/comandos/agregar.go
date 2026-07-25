package comandos

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/indice"
)

type ComandoAgregar struct {
	almacen *almacenamiento.AlmacenObjetos
}

func NuevoComandoAgregar(almacen *almacenamiento.AlmacenObjetos) *ComandoAgregar {
	return &ComandoAgregar{almacen: almacen}
}

func (c *ComandoAgregar) Ejecutar(salida io.Writer, rutas []string) error {
	ind, err := indice.CargarIndice()
	if err != nil {
		return err
	}

	for _, ruta := range rutas {
		if err := agregarRuta(c.almacen, ind, salida, ruta); err != nil {
			return err
		}
	}

	return ind.Guardar()
}

func agregarRuta(almacen *almacenamiento.AlmacenObjetos, ind *indice.Indice, salida io.Writer, ruta string) error {
	if err := validarRutaAgregar(ruta); err != nil {
		return err
	}

	info, err := os.Stat(ruta)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return agregarDirectorio(almacen, ind, salida, ruta)
	}

	return agregarArchivo(almacen, ind, salida, ruta)
}

func agregarArchivo(almacen *almacenamiento.AlmacenObjetos, ind *indice.Indice, salida io.Writer, ruta string) error {
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}

	hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		return err
	}

	ind.Agregar(hash, ruta)

	fmt.Fprintf(salida, "Agregado: %s (%s)\n", ruta, hash[:7])
	return nil
}

func agregarDirectorio(almacen *almacenamiento.AlmacenObjetos, ind *indice.Indice, salida io.Writer, rutaDir string) error {
	return filepath.WalkDir(rutaDir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			nombre := d.Name()
			if strings.HasPrefix(nombre, ".") {
				return filepath.SkipDir
			}
			return nil
		}

		if err := validarRutaAgregar(ruta); err != nil {
			return err
		}

		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}

		hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
		if err != nil {
			return err
		}

		rutaNormalizada := filepath.ToSlash(ruta)
		ind.Agregar(hash, rutaNormalizada)

		fmt.Fprintf(salida, "Agregado: %s (%s)\n", rutaNormalizada, hash[:7])
		return nil
	})
}

func validarRutaAgregar(rutaArchivo string) error {
	if filepath.IsAbs(rutaArchivo) {
		return fmt.Errorf("no se aceptan rutas absolutas")
	}

	partes := strings.Split(filepath.ToSlash(rutaArchivo), "/")
	for _, p := range partes {
		if p == ".." {
			return dominio.ErrRutaFueraRepositorio
		}
	}

	normalizada := filepath.ToSlash(rutaArchivo)
	if normalizada == ".minigit" || strings.HasPrefix(normalizada, ".minigit/") {
		return fmt.Errorf("no se pueden agregar archivos dentro de .minigit")
	}

	return nil
}
