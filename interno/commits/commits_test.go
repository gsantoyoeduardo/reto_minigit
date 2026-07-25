package commits

import (
	"os"
	"path/filepath"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
)

func prepararRepoCommits(t *testing.T) (string, *almacenamiento.AlmacenObjetos, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("", "minigit-comm-*")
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

func TestCrearCommit(t *testing.T) {
	_, almacen, limpiar := prepararRepoCommits(t)
	defer limpiar()

	arbolHash, err := almacen.Guardar(dominio.TipoArbol, []byte("contenido arbol"))
	if err != nil {
		t.Fatal(err)
	}

	creador := NuevoCreadorCommit(almacen)
	hash, err := creador.Crear(arbolHash, "commit de prueba")
	if err != nil {
		t.Fatalf("error al crear commit: %v", err)
	}
	if len(hash) != 64 {
		t.Errorf("hash del commit deberia tener 64 caracteres, tiene %d", len(hash))
	}

	lector := NuevoLectorCommit(almacen)
	commit, err := lector.Leer(hash)
	if err != nil {
		t.Fatalf("error al leer commit: %v", err)
	}
	if commit.ArbolHash != arbolHash {
		t.Errorf("ArbolHash = %q, esperado %q", commit.ArbolHash, arbolHash)
	}
	if commit.Mensaje != "commit de prueba" {
		t.Errorf("Mensaje = %q, esperado %q", commit.Mensaje, "commit de prueba")
	}
}

func TestCrearCommitConPadre(t *testing.T) {
	_, almacen, limpiar := prepararRepoCommits(t)
	defer limpiar()

	arbolHash, err := almacen.Guardar(dominio.TipoArbol, []byte("arbol inicial"))
	if err != nil {
		t.Fatal(err)
	}

	creador := NuevoCreadorCommit(almacen)

	hashPadre, err := creador.Crear(arbolHash, "commit inicial")
	if err != nil {
		t.Fatal(err)
	}

	hashHijo, err := creador.CrearConPadre(arbolHash, hashPadre, "segundo commit")
	if err != nil {
		t.Fatalf("error al crear commit con padre: %v", err)
	}

	lector := NuevoLectorCommit(almacen)
	hijo, err := lector.Leer(hashHijo)
	if err != nil {
		t.Fatal(err)
	}
	if hijo.PadreHash != hashPadre {
		t.Errorf("PadreHash = %q, esperado %q", hijo.PadreHash, hashPadre)
	}
}

func TestLeerCommitInexistente(t *testing.T) {
	_, almacen, limpiar := prepararRepoCommits(t)
	defer limpiar()

	lector := NuevoLectorCommit(almacen)
	_, err := lector.Leer("0000000000000000000000000000000000000000000000000000000000000001")
	if err == nil {
		t.Error("se esperaba error al leer commit inexistente")
	}
}

func TestLeerCommitTipoIncorrecto(t *testing.T) {
	_, almacen, limpiar := prepararRepoCommits(t)
	defer limpiar()

	hashBlob, err := almacen.Guardar(dominio.TipoBlob, []byte("no soy un commit"))
	if err != nil {
		t.Fatal(err)
	}

	lector := NuevoLectorCommit(almacen)
	_, err = lector.Leer(hashBlob)
	if err == nil {
		t.Error("se esperaba error al leer blob como commit")
	}
}

func TestObtenerArbol(t *testing.T) {
	_, almacen, limpiar := prepararRepoCommits(t)
	defer limpiar()

	arbolHash, err := almacen.Guardar(dominio.TipoArbol, []byte("arbol de prueba"))
	if err != nil {
		t.Fatal(err)
	}

	creador := NuevoCreadorCommit(almacen)
	hashCommit, err := creador.Crear(arbolHash, "commit con arbol")
	if err != nil {
		t.Fatal(err)
	}

	lector := NuevoLectorCommit(almacen)
	arbolObtenido, err := lector.ObtenerArbol(hashCommit)
	if err != nil {
		t.Fatalf("error al obtener arbol: %v", err)
	}
	if arbolObtenido != arbolHash {
		t.Errorf("arbol obtenido = %q, esperado %q", arbolObtenido, arbolHash)
	}
}
