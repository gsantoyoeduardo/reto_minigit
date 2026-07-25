package indice

import (
	"os"
	"path/filepath"
	"testing"
)

func prepararRepositorioTemporal(t *testing.T) (string, func()) {
	t.Helper()

	dir, err := os.MkdirTemp("", "minigit-indice-*")
	if err != nil {
		t.Fatalf("no se pudo crear directorio temporal: %v", err)
	}

	rutaMinigit := filepath.Join(dir, ".minigit")
	if err := os.MkdirAll(rutaMinigit, 0755); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear .minigit: %v", err)
	}

	dirOriginal, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo cambiar al directorio temporal: %v", err)
	}

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}

	return dir, limpiar
}

func TestIndiceVacio(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice, err := CargarIndice()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if indice.Contar() != 0 {
		t.Errorf("indice vacio deberia tener 0 entradas, tiene %d", indice.Contar())
	}
}

func TestAgregarYObtener(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	hash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	ruta := "archivo.txt"

	indice.Agregar(hash, ruta)

	if indice.Contar() != 1 {
		t.Errorf("esperado 1 entrada, hay %d", indice.Contar())
	}

	obtenido := indice.ObtenerHash(ruta)
	if obtenido != hash {
		t.Errorf("ObtenerHash() = %q, esperado %q", obtenido, hash)
	}

	vacio := indice.ObtenerHash("inexistente.txt")
	if vacio != "" {
		t.Errorf("ObtenerHash de ruta inexistente deberia retornar vacio, retorno %q", vacio)
	}
}

func TestReemplazarEntrada(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	ruta := "archivo.txt"
	hash1 := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	hash2 := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

	indice.Agregar(hash1, ruta)
	indice.Agregar(hash2, ruta)

	if indice.Contar() != 1 {
		t.Errorf("despues de reemplazar, deberia haber 1 entrada, hay %d", indice.Contar())
	}

	obtenido := indice.ObtenerHash(ruta)
	if obtenido != hash2 {
		t.Errorf("el hash deberia ser el reemplazado: %q != %q", obtenido, hash2)
	}
}

func TestEliminarEntrada(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	hash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	ruta := "archivo.txt"

	indice.Agregar(hash, ruta)
	if indice.Contar() != 1 {
		t.Fatal("no se pudo agregar entrada")
	}

	indice.Eliminar(ruta)
	if indice.Contar() != 0 {
		t.Errorf("despues de eliminar, deberia haber 0 entradas, hay %d", indice.Contar())
	}

	obtenido := indice.ObtenerHash(ruta)
	if obtenido != "" {
		t.Errorf("ObtenerHash despues de eliminar deberia retornar vacio, retorno %q", obtenido)
	}
}

func TestGuardarYCargar(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	indice.Agregar("aaaa0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "b.txt")
	indice.Agregar("ffff0000eeeeddddccccbbbbaaaa9999888877776666555544443333222211110000aaaa", "a.txt")

	if err := indice.Guardar(); err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	cargado, err := CargarIndice()
	if err != nil {
		t.Fatalf("error al cargar: %v", err)
	}

	if cargado.Contar() != 2 {
		t.Fatalf("esperado 2 entradas, hay %d", cargado.Contar())
	}

	if cargado.ObtenerHash("a.txt") == "" {
		t.Error("no se encontro a.txt despues de cargar")
	}
	if cargado.ObtenerHash("b.txt") == "" {
		t.Error("no se encontro b.txt despues de cargar")
	}
}

func TestOrdenAlGuardar(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	indice.Agregar("cccc0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "z.txt")
	indice.Agregar("aaaa0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "m.txt")
	indice.Agregar("bbbb0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "a.txt")

	if err := indice.Guardar(); err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	cargado, err := CargarIndice()
	if err != nil {
		t.Fatalf("error al cargar: %v", err)
	}

	rutas := cargado.Rutas()
	if len(rutas) != 3 {
		t.Fatalf("esperadas 3 rutas, hay %d", len(rutas))
	}

	if rutas[0] != "a.txt" || rutas[1] != "m.txt" || rutas[2] != "z.txt" {
		t.Errorf("orden incorrecto: %v, esperado [a.txt m.txt z.txt]", rutas)
	}
}

func TestRutasIndice(t *testing.T) {
	_, limpiar := prepararRepositorioTemporal(t)
	defer limpiar()

	indice := &Indice{}
	indice.Agregar("aaaa0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "src/main.go")
	indice.Agregar("bbbb0000111122223333444455556666777788889999aaaabbbbccccddddeeeeffff0000", "README.md")

	rutas := indice.Rutas()
	if len(rutas) != 2 {
		t.Fatalf("esperadas 2 rutas, hay %d", len(rutas))
	}

	rutaSet := make(map[string]bool)
	for _, r := range rutas {
		rutaSet[r] = true
	}
	if !rutaSet["src/main.go"] || !rutaSet["README.md"] {
		t.Errorf("rutas incorrectas: %v", rutas)
	}
}
