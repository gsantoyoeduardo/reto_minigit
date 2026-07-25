package restauracion

import (
	"os"
	"path/filepath"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/dominio"
	"minigit/interno/objeto"
	"minigit/interno/referencias"
	"minigit/interno/serializacion"
)

func prepararRepoRestauracion(t *testing.T) (string, *almacenamiento.AlmacenObjetos, *RestauradorArbol, func()) {
	t.Helper()
	dir, err := os.MkdirTemp("", "minigit-rest-*")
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

	lectorCommit := commits.NuevoLectorCommit(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	restaurador := NuevoRestauradorArbol(almacen, lectorCommit, lectorArbol)

	limpiar := func() {
		os.Chdir(dirOriginal)
		os.RemoveAll(dir)
	}
	return dir, almacen, restaurador, limpiar
}

func TestPlanRestauracion(t *testing.T) {
	plan := &PlanRestauracion{}
	if !plan.EsVacio() {
		t.Error("plan nuevo deberia estar vacio")
	}

	plan.Agregar(PasoRestauracion{Accion: CrearArchivo, Ruta: "test.txt", Contenido: []byte("test")})
	if plan.EsVacio() {
		t.Error("plan con un paso no deberia estar vacio")
	}
	if len(plan.Pasos) != 1 {
		t.Errorf("esperado 1 paso, hay %d", len(plan.Pasos))
	}
}

func TestCrearYAplicarPlan(t *testing.T) {
	dir, almacen, restaurador, limpiar := prepararRepoRestauracion(t)
	defer limpiar()

	blobHash, err := almacen.Guardar(dominio.TipoBlob, []byte("contenido de archivo restaurado"))
	if err != nil {
		t.Fatal(err)
	}

	hashBin, err := dominio.HexABinario(blobHash)
	if err != nil {
		t.Fatal(err)
	}

	entradas := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "archivo.txt", HashBinario: hashBin},
	}
	datosArbol := serializacion.SerializarArbol(entradas)
	arbolHash, err := almacen.Guardar(dominio.TipoArbol, datosArbol)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := restaurador.CrearPlanRestauracion(arbolHash, "")
	if err != nil {
		t.Fatalf("error al crear plan: %v", err)
	}
	if plan.EsVacio() {
		t.Fatal("plan no deberia estar vacio")
	}

	for i := range plan.Pasos {
		plan.Pasos[i].Ruta = filepath.Join(dir, plan.Pasos[i].Ruta)
	}

	if err := restaurador.AplicarPlan(plan); err != nil {
		t.Fatalf("error al aplicar plan: %v", err)
	}

	rutaArchivo := filepath.Join(dir, "archivo.txt")
	if _, err := os.Stat(rutaArchivo); err != nil {
		t.Fatalf("archivo no fue restaurado: %v", err)
	}
	contenido, err := os.ReadFile(rutaArchivo)
	if err != nil {
		t.Fatal(err)
	}
	if string(contenido) != "contenido de archivo restaurado" {
		t.Errorf("contenido = %q, esperado %q", string(contenido), "contenido de archivo restaurado")
	}
}

func TestPlanDirectorioAnidado(t *testing.T) {
	dir, almacen, restaurador, limpiar := prepararRepoRestauracion(t)
	defer limpiar()

	blobHash, err := almacen.Guardar(dominio.TipoBlob, []byte("contenido anidado"))
	if err != nil {
		t.Fatal(err)
	}
	hashBinBlob, _ := dominio.HexABinario(blobHash)

	entradasSub := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "profundo.txt", HashBinario: hashBinBlob},
	}
	datosSub := serializacion.SerializarArbol(entradasSub)
	hashSub, _ := almacen.Guardar(dominio.TipoArbol, datosSub)
	hashBinSub, _ := dominio.HexABinario(hashSub)

	entradasRaiz := []objeto.EntradaArbol{
		{Modo: "40000", Nombre: "subdir", HashBinario: hashBinSub},
	}
	datosRaiz := serializacion.SerializarArbol(entradasRaiz)
	arbolHash, _ := almacen.Guardar(dominio.TipoArbol, datosRaiz)

	plan, err := restaurador.CrearPlanRestauracion(arbolHash, "")
	if err != nil {
		t.Fatalf("error al crear plan: %v", err)
	}

	for i := range plan.Pasos {
		plan.Pasos[i].Ruta = filepath.Join(dir, plan.Pasos[i].Ruta)
	}

	if err := restaurador.AplicarPlan(plan); err != nil {
		t.Fatalf("error al aplicar plan: %v", err)
	}

	rutaArchivo := filepath.Join(dir, "subdir", "profundo.txt")
	if _, err := os.Stat(rutaArchivo); err != nil {
		t.Fatalf("archivo anidado no fue restaurado: %v", err)
	}
}

func TestVerificarCambiosLocales(t *testing.T) {
	dir, almacen, _, limpiar := prepararRepoRestauracion(t)
	defer limpiar()

	if err := os.WriteFile(filepath.Join(dir, "archivo.txt"), []byte("contenido original"), 0644); err != nil {
		t.Fatal(err)
	}

	blobHash := almacenamiento.CalcularHashBlob([]byte("contenido original"))
	hashBin, _ := dominio.HexABinario(blobHash)
	entradas := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "archivo.txt", HashBinario: hashBin},
	}
	datosArbol := serializacion.SerializarArbol(entradas)
	arbolHash, _ := almacen.Guardar(dominio.TipoArbol, datosArbol)

	creador := commits.NuevoCreadorCommit(almacen)
	hashCommit, err := creador.Crear(arbolHash, "commit inicial")
	if err != nil {
		t.Fatal(err)
	}

	gestorHEAD, err := referencias.NuevoGestorHEAD()
	if err != nil {
		t.Fatal(err)
	}
	if err := gestorHEAD.Escribir(hashCommit); err != nil {
		t.Fatal(err)
	}

	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		t.Fatal(err)
	}
	gestorRamas, err := referencias.NuevoGestorRamas()
	if err != nil {
		t.Fatal(err)
	}

	lectorCommit := commits.NuevoLectorCommit(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	restaurador := NuevoRestauradorArbol(almacen, lectorCommit, lectorArbol)

	servicio := NuevoServicioCambioRama(almacen, restaurador, gestorHEAD, gestorRamas, resolvedor)

	cambios, err := servicio.VerificarCambiosLocales()
	if err != nil {
		t.Fatalf("error al verificar cambios locales: %v", err)
	}
	if cambios {
		t.Error("no deberia haber cambios locales con archivo sin modificar")
	}

	if err := os.WriteFile(filepath.Join(dir, "archivo.txt"), []byte("contenido modificado!!!"), 0644); err != nil {
		t.Fatal(err)
	}

	cambios, err = servicio.VerificarCambiosLocales()
	if err != nil {
		t.Fatalf("error al verificar cambios locales: %v", err)
	}
	if !cambios {
		t.Error("deberia detectar cambios locales despues de modificar archivo")
	}
}
