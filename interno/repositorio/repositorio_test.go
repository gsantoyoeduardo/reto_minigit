package repositorio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func prepararDirTemporal(t *testing.T) (string, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("", "minigit-repo-*")
	if err != nil {
		t.Fatalf("no se pudo crear directorio temporal: %v", err)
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

func TestInicializarRepositorio(t *testing.T) {
	_, limpiar := prepararDirTemporal(t)
	defer limpiar()

	repo, err := InicializarRepositorio()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if repo.RutaMinigit == "" {
		t.Error("RutaMinigit no deberia estar vacia")
	}
	if repo.Raiz == "" {
		t.Error("Raiz no deberia estar vacia")
	}

	esperado := filepath.Join(repo.Raiz, ".minigit")
	if repo.RutaMinigit != esperado {
		t.Errorf("RutaMinigit = %q, esperado %q", repo.RutaMinigit, esperado)
	}

	// Verificar todas las carpetas y archivos
	casos := []string{
		filepath.Join(repo.RutaMinigit, "objects"),
		filepath.Join(repo.RutaMinigit, "refs", "heads"),
		filepath.Join(repo.RutaMinigit, "HEAD"),
		filepath.Join(repo.RutaMinigit, "index"),
		filepath.Join(repo.RutaMinigit, "config"),
	}
	for _, ruta := range casos {
		if _, err := os.Stat(ruta); err != nil {
			t.Errorf("no se encontro %s: %v", ruta, err)
		}
	}
}

func TestInicializarDosVeces(t *testing.T) {
	_, limpiar := prepararDirTemporal(t)
	defer limpiar()

	_, err := InicializarRepositorio()
	if err != nil {
		t.Fatalf("primer init fallo: %v", err)
	}

	_, err = InicializarRepositorio()
	if err == nil {
		t.Error("se esperaba error al inicializar sobre repositorio existente")
	}
}

func TestInicializarConArchivos(t *testing.T) {
	dir, limpiar := prepararDirTemporal(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "existente.txt"), []byte("hola"), 0644); err != nil {
		t.Fatal(err)
	}

	repo, err := InicializarRepositorio()
	if err != nil {
		t.Fatalf("error al inicializar con archivos existentes: %v", err)
	}

	if !EsRepositorio(repo.Raiz) {
		t.Error("EsRepositorio deberia retornar true")
	}
}

func TestEsRepositorio(t *testing.T) {
	dir, limpiar := prepararDirTemporal(t)
	defer limpiar()

	if EsRepositorio(dir) {
		t.Error("no deberia ser repositorio antes de init")
	}

	_, err := InicializarRepositorio()
	if err != nil {
		t.Fatal(err)
	}

	if !EsRepositorio(dir) {
		t.Error("deberia ser repositorio despues de init")
	}
}

func TestLocalizarRepositorio(t *testing.T) {
	_, limpiar := prepararDirTemporal(t)
	defer limpiar()

	_, err := InicializarRepositorio()
	if err != nil {
		t.Fatal(err)
	}

	repo, err := LocalizarRepositorio()
	if err != nil {
		t.Fatalf("error al localizar: %v", err)
	}
	if repo == nil {
		t.Fatal("repo no deberia ser nil")
	}

	subDir := filepath.Join(repo.Raiz, "subdir", "anidada")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(subDir); err != nil {
		t.Fatal(err)
	}

	repoDesdeSub, err := LocalizarRepositorio()
	if err != nil {
		t.Fatalf("error al localizar desde subdirectorio: %v", err)
	}
	if repoDesdeSub.Raiz != repo.Raiz {
		t.Errorf("raiz desde subdirectorio = %q, esperado %q", repoDesdeSub.Raiz, repo.Raiz)
	}
}

func TestLocalizarSinRepositorio(t *testing.T) {
	_, limpiar := prepararDirTemporal(t)
	defer limpiar()

	_, err := LocalizarRepositorio()
	if err == nil {
		t.Error("se esperaba error al localizar sin repositorio")
	}
}

func TestEstructuraRepositorioRutas(t *testing.T) {
	_, limpiar := prepararDirTemporal(t)
	defer limpiar()

	repo, err := InicializarRepositorio()
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasSuffix(repo.RutaObjetos(), "/objects") {
		t.Errorf("RutaObjetos = %q, deberia terminar en /objects", repo.RutaObjetos())
	}
	if !strings.HasSuffix(repo.RutaRefs(), "/refs") {
		t.Errorf("RutaRefs = %q, deberia terminar en /refs", repo.RutaRefs())
	}
	if !strings.HasSuffix(repo.RutaRefsHeads(), "/refs/heads") {
		t.Errorf("RutaRefsHeads = %q, deberia terminar en /refs/heads", repo.RutaRefsHeads())
	}
	if !strings.HasSuffix(repo.RutaHEAD(), "/HEAD") {
		t.Errorf("RutaHEAD = %q, deberia terminar en /HEAD", repo.RutaHEAD())
	}
	if !strings.HasSuffix(repo.RutaIndice(), "/index") {
		t.Errorf("RutaIndice = %q, deberia terminar en /index", repo.RutaIndice())
	}
	if !strings.HasSuffix(repo.RutaConfig(), "/config") {
		t.Errorf("RutaConfig = %q, deberia terminar en /config", repo.RutaConfig())
	}
}
