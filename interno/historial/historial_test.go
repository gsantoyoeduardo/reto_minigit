package historial

import (
	"os"
	"path/filepath"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/commits"
	"minigit/interno/dominio"
)

func prepararRepoTemporalConCommits(t *testing.T, numCommits int, mensajes []string) (string, *almacenamiento.AlmacenObjetos, []string, func()) {
	t.Helper()

	dir, err := os.MkdirTemp("", "minigit-hist-*")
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

	if err := os.WriteFile(filepath.Join(rutaMinigit, "index"), []byte{}, 0644); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear index: %v", err)
	}

	contenidoHEAD := "ref: refs/heads/main\n"
	if err := os.WriteFile(filepath.Join(rutaMinigit, "HEAD"), []byte(contenidoHEAD), 0644); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear HEAD: %v", err)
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

	var hashes []string
	var padreHash string

	for i := 0; i < numCommits; i++ {
		arbolHash, err := almacen.Guardar(dominio.TipoArbol, []byte("contenido arbol "+mensajes[i]))
		if err != nil {
			os.Chdir(dirOriginal)
			os.RemoveAll(dir)
			t.Fatalf("error al guardar arbol: %v", err)
		}

		creador := commits.NuevoCreadorCommit(almacen)
		var hash string
		if padreHash == "" {
			hash, err = creador.Crear(arbolHash, mensajes[i])
		} else {
			hash, err = creador.CrearConPadre(arbolHash, padreHash, mensajes[i])
		}
		if err != nil {
			os.Chdir(dirOriginal)
			os.RemoveAll(dir)
			t.Fatalf("error al crear commit %d: %v", i, err)
		}

		hashes = append(hashes, hash)
		padreHash = hash
	}

	if numCommits > 0 {
		rutaRama := filepath.Join(rutaMinigit, "refs", "heads", "main")
		if err := os.WriteFile(rutaRama, []byte(padreHash+"\n"), 0644); err != nil {
			os.Chdir(dirOriginal)
			os.RemoveAll(dir)
			t.Fatalf("no se pudo escribir rama: %v", err)
		}
	}

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}

	return dir, almacen, hashes, limpiar
}

func TestHistorialSinCommits(t *testing.T) {
	_, almacen, _, limpiar := prepararRepoTemporalConCommits(t, 0, nil)
	defer limpiar()

	lectorCommit := commits.NuevoLectorCommit(almacen)
	consultor := NuevoConsultorHistorial(almacen, lectorCommit)

	historial, err := consultor.ObtenerHistorial()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(historial) != 0 {
		t.Errorf("historial sin commits deberia ser vacio, tiene %d entradas", len(historial))
	}
}

func TestHistorialConCommits(t *testing.T) {
	mensajes := []string{"commit inicial", "segundo commit", "tercer commit"}
	_, almacen, hashes, limpiar := prepararRepoTemporalConCommits(t, 3, mensajes)
	defer limpiar()

	lectorCommit := commits.NuevoLectorCommit(almacen)
	consultor := NuevoConsultorHistorial(almacen, lectorCommit)

	historial, err := consultor.ObtenerHistorial()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if len(historial) != 3 {
		t.Fatalf("esperados 3 commits, hay %d", len(historial))
	}

	if historial[0].Hash != hashes[2] {
		t.Errorf("primer commit en historial deberia ser el mas reciente: %q != %q", historial[0].Hash[:7], hashes[2][:7])
	}
	if historial[0].Mensaje != "tercer commit" {
		t.Errorf("mensaje incorrecto: %q", historial[0].Mensaje)
	}

	if historial[1].Mensaje != "segundo commit" {
		t.Errorf("mensaje incorrecto: %q", historial[1].Mensaje)
	}

	if historial[2].Mensaje != "commit inicial" {
		t.Errorf("mensaje incorrecto: %q", historial[2].Mensaje)
	}

	if historial[2].Hash != hashes[0] {
		t.Errorf("ultimo commit deberia ser el inicial: %q != %q", historial[2].Hash[:7], hashes[0][:7])
	}
}

func TestHistorialDesde(t *testing.T) {
	mensajes := []string{"commit0", "commit1", "commit2"}
	_, almacen, hashes, limpiar := prepararRepoTemporalConCommits(t, 3, mensajes)
	defer limpiar()

	lectorCommit := commits.NuevoLectorCommit(almacen)
	consultor := NuevoConsultorHistorial(almacen, lectorCommit)

	historial, err := consultor.ObtenerHistorialDesde(hashes[1])
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if len(historial) != 2 {
		t.Fatalf("esperados 2 commits desde hash[1], hay %d", len(historial))
	}

	if historial[0].Hash != hashes[1] {
		t.Errorf("primer elemento deberia ser hash[1]")
	}
	if historial[1].Hash != hashes[0] {
		t.Errorf("segundo elemento deberia ser hash[0]")
	}
}

func TestContarCommits(t *testing.T) {
	mensajes := []string{"c1", "c2"}
	_, almacen, _, limpiar := prepararRepoTemporalConCommits(t, 2, mensajes)
	defer limpiar()

	lectorCommit := commits.NuevoLectorCommit(almacen)
	consultor := NuevoConsultorHistorial(almacen, lectorCommit)

	contador, err := consultor.ContarCommits()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if contador != 2 {
		t.Errorf("contador = %d, esperado 2", contador)
	}
}

func TestHistorialDesdeVacio(t *testing.T) {
	_, almacen, _, limpiar := prepararRepoTemporalConCommits(t, 0, nil)
	defer limpiar()

	lectorCommit := commits.NuevoLectorCommit(almacen)
	consultor := NuevoConsultorHistorial(almacen, lectorCommit)

	historial, err := consultor.ObtenerHistorialDesde("")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(historial) != 0 {
		t.Errorf("historial desde vacio deberia ser vacio")
	}
}

func TestResumenCommit(t *testing.T) {
	resumen := ResumenCommit{
		Hash:    "abc123def456",
		Autor:   "Test <test@test.com>",
		Fecha:   "2024-01-15 12:00:00",
		Mensaje: "mensaje de prueba",
	}

	if resumen.Hash != "abc123def456" {
		t.Errorf("Hash incorrecto")
	}
	if resumen.Autor != "Test <test@test.com>" {
		t.Errorf("Autor incorrecto")
	}
	if resumen.Mensaje != "mensaje de prueba" {
		t.Errorf("Mensaje incorrecto")
	}
}
