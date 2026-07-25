package referencias

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"minigit/interno/repositorio"
)

func prepararRepoTemporalRefs(t *testing.T) (string, func()) {
	t.Helper()

	dir, err := os.MkdirTemp("", "minigit-refs-*")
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

	contenidoHEAD := "ref: refs/heads/main\n"
	if err := os.WriteFile(filepath.Join(rutaMinigit, "HEAD"), []byte(contenidoHEAD), 0644); err != nil {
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

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}

	return dir, limpiar
}

func TestHEADInicial(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorHEAD()
	if err != nil {
		t.Fatalf("error al crear gestor HEAD: %v", err)
	}

	ref, err := gestor.Leer()
	if err != nil {
		t.Fatalf("error al leer HEAD: %v", err)
	}

	if !strings.Contains(ref, "main") {
		t.Errorf("HEAD inicial deberia apuntar a main, pero contiene: %q", ref)
	}
}

func TestCrearRama(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorRamas()
	if err != nil {
		t.Fatalf("error al crear gestor ramas: %v", err)
	}

	hashCommit := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	if err := gestor.Crear("feature", hashCommit); err != nil {
		t.Fatalf("error al crear rama: %v", err)
	}

	if !gestor.Existe("feature") {
		t.Error("la rama feature deberia existir")
	}

	leido, err := gestor.Leer("feature")
	if err != nil {
		t.Fatalf("error al leer rama: %v", err)
	}
	if leido != hashCommit {
		t.Errorf("hash de rama = %q, esperado %q", leido, hashCommit)
	}
}

func TestCrearRamaDuplicada(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorRamas()
	if err != nil {
		t.Fatalf("error al crear gestor ramas: %v", err)
	}

	hashCommit := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	if err := gestor.Crear("develop", hashCommit); err != nil {
		t.Fatalf("error al crear rama: %v", err)
	}

	err = gestor.Crear("develop", hashCommit)
	if err == nil {
		t.Error("se esperaba error por rama duplicada")
	}
}

func TestNombreRamaInvalido(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorRamas()
	if err != nil {
		t.Fatalf("error al crear gestor ramas: %v", err)
	}

	hashCommit := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

	nombresInvalidos := []string{"", "rama con espacios", "rama/con/slash", "rama@invalida"}

	for _, nombre := range nombresInvalidos {
		err := gestor.Crear(nombre, hashCommit)
		if err == nil {
			t.Errorf("se esperaba error para nombre invalido: %q", nombre)
		}
	}
}

func TestResolverHEAD(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestorHEAD, err := NuevoGestorHEAD()
	if err != nil {
		t.Fatalf("error al crear gestor HEAD: %v", err)
	}

	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		t.Fatalf("error al localizar repo: %v", err)
	}

	hashCommit := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	rutaRama := filepath.Join(repo.RutaRefsHeads(), "main")
	if err := os.WriteFile(rutaRama, []byte(hashCommit+"\n"), 0644); err != nil {
		t.Fatalf("no se pudo crear archivo de rama: %v", err)
	}

	resuelto, err := gestorHEAD.Resolver()
	if err != nil {
		t.Fatalf("error al resolver HEAD: %v", err)
	}
	if resuelto != hashCommit {
		t.Errorf("HEAD resuelto = %q, esperado %q", resuelto, hashCommit)
	}
}

func TestActualizarHEAD(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		t.Fatalf("error al localizar repo: %v", err)
	}

	rutaRama := filepath.Join(repo.RutaRefsHeads(), "main")
	hashInicial := "1111111111111111111111111111111111111111111111111111111111111111"
	if err := os.WriteFile(rutaRama, []byte(hashInicial+"\n"), 0644); err != nil {
		t.Fatalf("no se pudo crear archivo de rama: %v", err)
	}

	gestorHEAD, err := NuevoGestorHEAD()
	if err != nil {
		t.Fatalf("error al crear gestor HEAD: %v", err)
	}

	nuevoHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	if err := gestorHEAD.Escribir(nuevoHash); err != nil {
		t.Fatalf("error al escribir HEAD: %v", err)
	}

	leido, err := gestorHEAD.Resolver()
	if err != nil {
		t.Fatalf("error al leer HEAD: %v", err)
	}
	if leido != nuevoHash {
		t.Errorf("HEAD actualizado = %q, esperado %q", leido, nuevoHash)
	}
}

func TestApuntarARama(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestorHEAD, err := NuevoGestorHEAD()
	if err != nil {
		t.Fatalf("error al crear gestor HEAD: %v", err)
	}

	if err := gestorHEAD.ApuntarARama("develop"); err != nil {
		t.Fatalf("error al apuntar a rama: %v", err)
	}

	ref, err := gestorHEAD.Leer()
	if err != nil {
		t.Fatalf("error al leer HEAD: %v", err)
	}

	if !strings.Contains(ref, "develop") {
		t.Errorf("HEAD deberia apuntar a develop, contiene: %q", ref)
	}
}

func TestListarRamas(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorRamas()
	if err != nil {
		t.Fatalf("error al crear gestor ramas: %v", err)
	}

	ramas, err := gestor.Listar()
	if err != nil {
		t.Fatalf("error al listar: %v", err)
	}
	if len(ramas) != 0 {
		t.Errorf("inicialmente deberia haber 0 ramas, hay %d", len(ramas))
	}

	hash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	gestor.Crear("feature1", hash)
	gestor.Crear("feature2", hash)

	ramas, err = gestor.Listar()
	if err != nil {
		t.Fatalf("error al listar: %v", err)
	}
	if len(ramas) != 2 {
		t.Errorf("deberia haber 2 ramas, hay %d", len(ramas))
	}

	nombres := make(map[string]bool)
	for _, r := range ramas {
		nombres[r] = true
	}
	if !nombres["feature1"] || !nombres["feature2"] {
		t.Errorf("faltan ramas en la lista: %v", ramas)
	}
}

func TestEliminarRama(t *testing.T) {
	_, limpiar := prepararRepoTemporalRefs(t)
	defer limpiar()

	gestor, err := NuevoGestorRamas()
	if err != nil {
		t.Fatalf("error al crear gestor ramas: %v", err)
	}

	hash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	if err := gestor.Crear("temp-branch", hash); err != nil {
		t.Fatalf("error al crear rama: %v", err)
	}

	if err := gestor.Eliminar("temp-branch"); err != nil {
		t.Fatalf("error al eliminar rama: %v", err)
	}

	if gestor.Existe("temp-branch") {
		t.Error("la rama eliminada deberia no existir")
	}

	err = gestor.Eliminar("inexistente")
	if err == nil {
		t.Error("se esperaba error al eliminar rama inexistente")
	}
}
