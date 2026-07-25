package arboles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
)

func prepararRepoArboles(t *testing.T) (string, *almacenamiento.AlmacenObjetos, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("", "minigit-arb-*")
	if err != nil {
		t.Fatalf("no se pudo crear directorio temporal: %v", err)
	}

	rutaMinigit := filepath.Join(dir, ".minigit")
	dirs := []string{
		filepath.Join(rutaMinigit, "objects"),
		filepath.Join(rutaMinigit, "refs", "heads"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			os.RemoveAll(dir)
			t.Fatalf("no se pudo crear %s: %v", d, err)
		}
	}
	if err := os.WriteFile(filepath.Join(rutaMinigit, "HEAD"), []byte("ref: refs/heads/main\n"), 0644); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear HEAD: %v", err)
	}
	if err := os.WriteFile(filepath.Join(rutaMinigit, "index"), []byte{}, 0644); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear index: %v", err)
	}

	dirOriginal, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo cambiar al directorio temporal: %v", err)
	}

	almacen, err := almacenamiento.NuevoAlmacenObjetos()
	if err != nil {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
		t.Fatalf("error al crear almacen: %v", err)
	}

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}
	return dir, almacen, limpiar
}

func TestConstruirDesdeDirectorio(t *testing.T) {
	dir, almacen, limpiar := prepararRepoArboles(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("contenido a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "src"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "main.go"), []byte("package main"), 0644); err != nil {
		t.Fatal(err)
	}

	constructor := NuevoConstructorArbol(almacen)
	hash, err := constructor.ConstruirDesdeDirectorio(dir)
	if err != nil {
		t.Fatalf("error al construir arbol: %v", err)
	}
	if len(hash) != 64 {
		t.Errorf("hash del arbol deberia tener 64 caracteres, tiene %d", len(hash))
	}

	lector := NuevoLectorArbol(almacen)
	entradas, err := lector.LeerEntradas(hash)
	if err != nil {
		t.Fatalf("error al leer arbol: %v", err)
	}
	if len(entradas) != 2 {
		t.Errorf("esperadas 2 entradas, hay %d", len(entradas))
	}
}

func TestLectorArbolTipoIncorrecto(t *testing.T) {
	_, almacen, limpiar := prepararRepoArboles(t)
	defer limpiar()

	hashBlob, err := almacen.Guardar(dominio.TipoBlob, []byte("no soy un arbol"))
	if err != nil {
		t.Fatal(err)
	}

	lector := NuevoLectorArbol(almacen)
	_, err = lector.LeerEntradas(hashBlob)
	if err == nil {
		t.Error("se esperaba error al leer blob como arbol")
	}
}

func TestListar(t *testing.T) {
	dir, almacen, limpiar := prepararRepoArboles(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}

	constructor := NuevoConstructorArbol(almacen)
	hash, err := constructor.ConstruirDesdeDirectorio(dir)
	if err != nil {
		t.Fatalf("error al construir arbol: %v", err)
	}

	lector := NuevoLectorArbol(almacen)
	listado, err := lector.Listar(hash)
	if err != nil {
		t.Fatalf("error al listar: %v", err)
	}
	if !strings.Contains(listado, "a.txt") || !strings.Contains(listado, "b.txt") {
		t.Errorf("listado incompleto: %s", listado)
	}
}

func TestListarRecursivo(t *testing.T) {
	dir, almacen, limpiar := prepararRepoArboles(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("readme"), 0644); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(dir, "docs")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "guia.txt"), []byte("guia"), 0644); err != nil {
		t.Fatal(err)
	}

	constructor := NuevoConstructorArbol(almacen)
	hash, err := constructor.ConstruirDesdeDirectorio(dir)
	if err != nil {
		t.Fatalf("error al construir arbol: %v", err)
	}

	lector := NuevoLectorArbol(almacen)
	listado, err := lector.ListarRecursivo(hash, "")
	if err != nil {
		t.Fatalf("error al listar recursivo: %v", err)
	}
	if !strings.Contains(listado, "README.md") {
		t.Error("falta README.md en listado recursivo")
	}
	if !strings.Contains(listado, "docs") {
		t.Error("falta docs en listado recursivo")
	}
	if !strings.Contains(listado, "guia.txt") {
		t.Error("falta guia.txt en listado recursivo")
	}
}

func TestConstruirDesdeDirectorioDeterministico(t *testing.T) {
	dir, almacen, limpiar := prepararRepoArboles(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "z.txt"), []byte("z"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "m.txt"), []byte("m"), 0644); err != nil {
		t.Fatal(err)
	}

	constructor := NuevoConstructorArbol(almacen)
	h1, err := constructor.ConstruirDesdeDirectorio(dir)
	if err != nil {
		t.Fatal(err)
	}
	h2, err := constructor.ConstruirDesdeDirectorio(dir)
	if err != nil {
		t.Fatal(err)
	}
	if h1 != h2 {
		t.Errorf("arboles identicos deben tener mismo hash: %s != %s", h1[:7], h2[:7])
	}
}
