package estado

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/dominio"
	"minigit/interno/indice"
	"minigit/interno/objeto"
	"minigit/interno/referencias"
)

func prepararRepoTemporalEstado(t *testing.T) (string, *almacenamiento.AlmacenObjetos, func()) {
	t.Helper()

	dir, err := os.MkdirTemp("", "minigit-estado-*")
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

func hashBlob(contenido []byte) string {
	encabezado := fmt.Sprintf("blob %d\x00", len(contenido))
	datos := append([]byte(encabezado), contenido...)
	return almacenamiento.CalcularHash(datos)
}

func escribirArchivo(t *testing.T, nombre string, contenido []byte) {
	t.Helper()
	if err := os.WriteFile(nombre, contenido, 0644); err != nil {
		t.Fatalf("error al escribir archivo %s: %v", nombre, err)
	}
}

func TestEstadoLimpio(t *testing.T) {
	_, almacen, limpiar := prepararRepoTemporalEstado(t)
	defer limpiar()

	contenido := []byte("archivo sin cambios")
	escribirArchivo(t, "test.txt", contenido)

	hash := hashBlob(contenido)
	if err := guardarEnIndice(t, "test.txt", hash); err != nil {
		t.Fatalf("error al guardar indice: %v", err)
	}

	hashArbol, err := guardarArbolBlobEnRepo(almacen, hash, "test.txt")
	if err != nil {
		t.Fatalf("error al guardar arbol: %v", err)
	}

	creador := commits.NuevoCreadorCommit(almacen)
	hashCommit, err := creador.Crear(hashArbol, "commit inicial")
	if err != nil {
		t.Fatalf("error al crear commit: %v", err)
	}

	gestorHEAD, err := referencias.NuevoGestorHEAD()
	if err != nil {
		t.Fatalf("error al crear gestor HEAD: %v", err)
	}
	if err := gestorHEAD.Escribir(hashCommit); err != nil {
		t.Fatalf("error al escribir HEAD: %v", err)
	}

	lectorCommit := commits.NuevoLectorCommit(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		t.Fatalf("error al crear resolvedor: %v", err)
	}

	calc := NuevoCalculadorEstado(almacen, lectorCommit, lectorArbol, resolvedor)
	resultados, err := calc.Calcular()
	if err != nil {
		t.Fatalf("error al calcular estado: %v", err)
	}

	for _, r := range resultados {
		if r.Ruta == "test.txt" {
			t.Error("archivo sin cambios no deberia aparecer en resultados de estado")
		}
	}
}

func TestArchivoNuevo(t *testing.T) {
	_, almacen, limpiar := prepararRepoTemporalEstado(t)
	defer limpiar()

	contenido := []byte("archivo nuevo sin agregar")
	escribirArchivo(t, "nuevo.txt", contenido)

	lectorCommit := commits.NuevoLectorCommit(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		t.Fatalf("error al crear resolvedor: %v", err)
	}

	calc := NuevoCalculadorEstado(almacen, lectorCommit, lectorArbol, resolvedor)
	resultados, err := calc.Calcular()
	if err != nil {
		t.Fatalf("error al calcular estado: %v", err)
	}

	encontrado := false
	for _, r := range resultados {
		if r.Ruta == "nuevo.txt" && r.Estado == NuevoNoPreparado {
			encontrado = true
		}
	}
	if !encontrado {
		t.Error("archivo nuevo deberia aparecer como NuevoNoPreparado")
	}
}

func TestArchivoModificado(t *testing.T) {
	_, almacen, limpiar := prepararRepoTemporalEstado(t)
	defer limpiar()

	contenidoOriginal := []byte("contenido original")
	escribirArchivo(t, "modificado.txt", contenidoOriginal)

	hashOriginal := hashBlob(contenidoOriginal)

	if err := guardarEnIndice(t, "modificado.txt", hashOriginal); err != nil {
		t.Fatalf("error al guardar indice: %v", err)
	}

	contenidoModificado := []byte("contenido modificado")
	escribirArchivo(t, "modificado.txt", contenidoModificado)

	lectorCommit := commits.NuevoLectorCommit(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		t.Fatalf("error al crear resolvedor: %v", err)
	}

	calc := NuevoCalculadorEstado(almacen, lectorCommit, lectorArbol, resolvedor)
	resultados, err := calc.Calcular()
	if err != nil {
		t.Fatalf("error al calcular estado: %v", err)
	}

	encontrado := false
	for _, r := range resultados {
		if r.Ruta == "modificado.txt" && r.Estado == ModificadoNoPreparado {
			encontrado = true
		}
	}
	if !encontrado {
		t.Error("archivo modificado deberia aparecer como ModificadoNoPreparado")
		t.Logf("resultados: %+v", resultados)
	}
}

func guardarEnIndice(t *testing.T, ruta string, hash string) error {
	t.Helper()
	idx, err := indice.CargarIndice()
	if err != nil {
		return err
	}
	idx.Agregar(hash, ruta)
	return idx.Guardar()
}

func guardarArbolBlobEnRepo(almacen *almacenamiento.AlmacenObjetos, hashBlob string, nombre string) (string, error) {
	hashBin, err := dominio.HexABinario(hashBlob)
	if err != nil {
		return "", err
	}

	entradas := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: nombre, HashBinario: hashBin},
	}

	datosArbol := serializarArbolManual(entradas)
	return almacen.Guardar(dominio.TipoArbol, datosArbol)
}

func serializarArbolManual(entradas []objeto.EntradaArbol) []byte {
	var buf []byte
	for _, e := range entradas {
		encabezado := []byte(e.Modo + " " + e.Nombre + "\x00")
		buf = append(buf, encabezado...)
		buf = append(buf, e.HashBinario...)
	}
	return buf
}

func TestEstadoArchivoConstantes(t *testing.T) {
	casos := []struct {
		nombre   string
		estado   EstadoArchivo
		esperado string
	}{
		{"SinCambios", SinCambios, "sin_cambios"},
		{"NuevoNoPreparado", NuevoNoPreparado, "nuevo_no_preparado"},
		{"NuevoPreparado", NuevoPreparado, "nuevo_preparado"},
		{"ModificadoNoPreparado", ModificadoNoPreparado, "modificado_no_preparado"},
		{"ModificadoPreparado", ModificadoPreparado, "modificado_preparado"},
		{"EliminadoNoPreparado", EliminadoNoPreparado, "eliminado_no_preparado"},
		{"EliminadoPreparado", EliminadoPreparado, "eliminado_preparado"},
	}

	for _, c := range casos {
		if string(c.estado) != c.esperado {
			t.Errorf("%s = %q, esperado %q", c.nombre, c.estado, c.esperado)
		}
	}
}

func TestResultadoEstadoStruct(t *testing.T) {
	r := ResultadoEstado{
		Ruta:   "archivo.go",
		Estado: ModificadoPreparado,
	}

	if r.Ruta != "archivo.go" {
		t.Errorf("Ruta incorrecta")
	}
	if r.Estado != ModificadoPreparado {
		t.Errorf("Estado incorrecto")
	}
}
