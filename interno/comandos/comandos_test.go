package comandos

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/dominio"
	"minigit/interno/indice"
	"minigit/interno/referencias"
)

func prepararRepoComandos(t *testing.T) (string, *almacenamiento.AlmacenObjetos, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("", "minigit-cmds-*")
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

	almacen, _ := almacenamiento.NuevoAlmacenObjetos()

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}
	return dir, almacen, limpiar
}

func TestComandoCrearObjeto(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	rutaRelativa := "test.txt"
	if err := os.WriteFile(filepath.Join(dir, rutaRelativa), []byte("contenido de prueba"), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := NuevoComandoCrearObjeto(almacen)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf, rutaRelativa); err != nil {
		t.Fatalf("error al ejecutar hash-objeto: %v", err)
	}

	hash := strings.TrimSpace(buf.String())
	if len(hash) != 64 {
		t.Errorf("hash deberia tener 64 caracteres, tiene %d", len(hash))
	}
}

func TestComandoMostrarObjeto(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	contenido := []byte("contenido para cat-file")
	if err := os.WriteFile(filepath.Join(dir, "original.txt"), contenido, 0644); err != nil {
		t.Fatal(err)
	}

	hash, _ := almacen.Guardar(dominio.TipoBlob, contenido)

	cmdTipo := NuevoComandoMostrarObjeto(almacen)
	var buf1 bytes.Buffer
	if err := cmdTipo.Ejecutar(&buf1, hash, true, false); err != nil {
		t.Fatalf("error en cat-file -t: %v", err)
	}
	if !strings.Contains(buf1.String(), "blob") {
		t.Errorf("tipo esperado blob, se obtuvo: %s", buf1.String())
	}

	var buf2 bytes.Buffer
	if err := cmdTipo.Ejecutar(&buf2, hash, false, true); err != nil {
		t.Fatalf("error en cat-file -p: %v", err)
	}
	if buf2.String() != string(contenido) {
		t.Errorf("contenido = %q, esperado %q", buf2.String(), string(contenido))
	}

	arbolHash, _ := almacen.Guardar(dominio.TipoArbol, []byte("contenido arbol"))
	creador := commits.NuevoCreadorCommit(almacen)
	hashCommit, _ := creador.Crear(arbolHash, "mensaje commit")
	var buf3 bytes.Buffer
	if err := cmdTipo.Ejecutar(&buf3, hashCommit, false, true); err != nil {
		t.Fatalf("error en cat-file -p para commit: %v", err)
	}
	if !strings.Contains(buf3.String(), "mensaje commit") {
		t.Errorf("salida de commit no contiene el mensaje: %s", buf3.String())
	}
}

func TestComandoAgregar(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	rutaRelativa := "archivo.txt"
	if err := os.WriteFile(filepath.Join(dir, rutaRelativa), []byte("contenido"), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf, []string{rutaRelativa}); err != nil {
		t.Fatalf("error al ejecutar agregar: %v", err)
	}

	if !strings.Contains(buf.String(), "Agregado:") {
		t.Error("salida de agregar no contiene 'Agregado:'")
	}

	ind, err := indice.CargarIndice()
	if err != nil {
		t.Fatal(err)
	}
	if ind.Contar() != 1 {
		t.Errorf("indice deberia tener 1 entrada, tiene %d", ind.Contar())
	}
}

func TestComandoAgregarMultiple(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0644)

	cmd := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf, []string{"a.txt", "b.txt"}); err != nil {
		t.Fatalf("error al agregar multiples: %v", err)
	}

	if strings.Count(buf.String(), "Agregado:") != 2 {
		t.Errorf("esperados 2 'Agregado:', se obtuvo: %s", buf.String())
	}

	ind, _ := indice.CargarIndice()
	if ind.Contar() != 2 {
		t.Errorf("indice deberia tener 2 entradas, tiene %d", ind.Contar())
	}
}

func TestComandoAgregarDirectorio(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	subDir := filepath.Join(dir, "sub")
	os.MkdirAll(subDir, 0755)
	os.WriteFile(filepath.Join(subDir, "f1.txt"), []byte("f1"), 0644)
	os.WriteFile(filepath.Join(subDir, "f2.txt"), []byte("f2"), 0644)

	cmd := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf, []string{"sub"}); err != nil {
		t.Fatalf("error al agregar directorio: %v", err)
	}

	ind, _ := indice.CargarIndice()
	if ind.Contar() < 2 {
		t.Errorf("indice deberia tener al menos 2 entradas, tiene %d", ind.Contar())
	}
}

func TestComandoAgregarRechazaMinigit(t *testing.T) {
	_, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	cmd := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	err := cmd.Ejecutar(&buf, []string{".minigit/HEAD"})
	if err == nil {
		t.Error("se esperaba error al agregar archivo de .minigit")
	}
	if !strings.Contains(err.Error(), "no se pueden agregar") {
		t.Errorf("error inesperado: %v", err)
	}
}

func TestComandoConfirmar(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	os.WriteFile(filepath.Join(dir, "commit_test.txt"), []byte("contenido commit"), 0644)

	gestorHEAD, _ := referencias.NuevoGestorHEAD()
	lectorCommit := commits.NuevoLectorCommit(almacen)

	cmdAgregar := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	cmdAgregar.Ejecutar(&buf, []string{"commit_test.txt"})

	cmdConfirmar := NuevoComandoConfirmar(almacen, lectorCommit, gestorHEAD)
	var buf2 bytes.Buffer
	if err := cmdConfirmar.Ejecutar(&buf2, "commit de integracion"); err != nil {
		t.Fatalf("error al confirmar: %v", err)
	}

	salida := buf2.String()
	if !strings.Contains(salida, "commit de integracion") {
		t.Errorf("salida de confirmar no contiene el mensaje: %s", salida)
	}

	resolvedor, _ := referencias.NuevoResolvedorReferencias()
	hashActual, _ := resolvedor.ResolverCommitActual()
	if len(hashActual) != 64 {
		t.Errorf("hash del commit deberia tener 64 caracteres, tiene %d", len(hashActual))
	}
}

func TestComandoAgregarArchivoInexistente(t *testing.T) {
	_, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	cmd := NuevoComandoAgregar(almacen)
	var buf bytes.Buffer
	err := cmd.Ejecutar(&buf, []string{"no_existe.txt"})
	if err == nil {
		t.Error("se esperaba error al agregar archivo inexistente")
	}
}

func TestComandoMostrarObjetoInexistente(t *testing.T) {
	_, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	cmd := NuevoComandoMostrarObjeto(almacen)
	var buf bytes.Buffer
	err := cmd.Ejecutar(&buf, "0000000000000000000000000000000000000000000000000000000000000001", true, false)
	if err == nil {
		t.Error("se esperaba error al mostrar objeto inexistente")
	}
}

func TestComandoEscribirArbol(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	os.WriteFile(filepath.Join(dir, "tree_test.txt"), []byte("arbol"), 0644)

	constructorArbol := arboles.NuevoConstructorArbol(almacen)
	cmd := NuevoComandoEscribirArbol(constructorArbol)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf); err != nil {
		t.Fatalf("error al ejecutar write-tree: %v", err)
	}

	hash := strings.TrimSpace(buf.String())
	if len(hash) != 64 {
		t.Errorf("hash del arbol deberia tener 64 caracteres, tiene %d", len(hash))
	}
}

func TestComandoListarArbol(t *testing.T) {
	dir, almacen, limpiar := prepararRepoComandos(t)
	defer limpiar()

	os.WriteFile(filepath.Join(dir, "ls_test.txt"), []byte("arbol"), 0644)

	constructorArbol := arboles.NuevoConstructorArbol(almacen)
	hash, _ := constructorArbol.ConstruirDesdeDirectorio(dir)

	lectorArbol := arboles.NuevoLectorArbol(almacen)

	cmd := NuevoComandoListarArbol(lectorArbol)
	var buf bytes.Buffer
	if err := cmd.Ejecutar(&buf, hash, false); err != nil {
		t.Fatalf("error al ejecutar ls-tree: %v", err)
	}
	if !strings.Contains(buf.String(), "ls_test.txt") {
		t.Errorf("listado no contiene ls_test.txt: %s", buf.String())
	}
}
