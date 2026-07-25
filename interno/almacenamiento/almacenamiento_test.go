package almacenamiento

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"minigit/interno/dominio"
)

func prepararRepoTemporal(t *testing.T) (string, func()) {
	t.Helper()

	dir, err := os.MkdirTemp("", "minigit-alm-*")
	if err != nil {
		t.Fatalf("no se pudo crear directorio temporal: %v", err)
	}

	rutaMinigit := filepath.Join(dir, ".minigit")
	rutaObjects := filepath.Join(rutaMinigit, "objects")
	if err := os.MkdirAll(rutaObjects, 0755); err != nil {
		os.RemoveAll(dir)
		t.Fatalf("no se pudo crear .minigit/objects: %v", err)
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

func TestGuardarYLeerBlob(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("contenido de blob de prueba")
	hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	if len(hash) != 64 {
		t.Errorf("hash debe tener 64 caracteres hex, tiene %d", len(hash))
	}

	tipo, leido, err := almacen.Leer(hash)
	if err != nil {
		t.Fatalf("error al leer: %v", err)
	}

	if tipo != dominio.TipoBlob {
		t.Errorf("tipo = %q, esperado %q", tipo, dominio.TipoBlob)
	}
	if !bytes.Equal(leido, contenido) {
		t.Error("el contenido leido no coincide con el original")
	}
}

func TestGuardarYLeerArbol(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("contenido de arbol")
	hash, err := almacen.Guardar(dominio.TipoArbol, contenido)
	if err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	tipo, leido, err := almacen.Leer(hash)
	if err != nil {
		t.Fatalf("error al leer: %v", err)
	}

	if tipo != dominio.TipoArbol {
		t.Errorf("tipo = %q, esperado %q", tipo, dominio.TipoArbol)
	}
	if !bytes.Equal(leido, contenido) {
		t.Error("el contenido leido no coincide con el original")
	}
}

func TestVerificarIntegridad(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("objeto integro")
	hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	verificador := NuevoVerificadorObjetos(almacen)

	err = verificador.VerificarIntegridad(hash)
	if err != nil {
		t.Fatalf("objeto integro deberia pasar verificacion: %v", err)
	}

	rutaObjeto := filepath.Join(almacen.rutaRepo, "objects", hash[:2], hash[2:])
	if err := os.WriteFile(rutaObjeto, []byte("datos corruptos"), 0644); err != nil {
		t.Fatalf("no se pudo corromper el objeto: %v", err)
	}

	err = verificador.VerificarIntegridad(hash)
	if err == nil {
		t.Error("se esperaba error por objeto corrupto")
	}
}

func TestHashNoCoincide(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("contenido original")
	hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	rutaObjeto := filepath.Join(almacen.rutaRepo, "objects", hash[:2], hash[2:])
	datosAlterados := []byte("contenido modificado")
	encabezado := []byte("blob 19\x00")
	datosMal := append(encabezado, datosAlterados...)
	comprimido, _ := Comprimir(datosMal)
	if err := os.WriteFile(rutaObjeto, comprimido, 0644); err != nil {
		t.Fatalf("no se pudo modificar el objeto: %v", err)
	}

	_, _, err = almacen.Leer(hash)
	if err == nil {
		t.Error("se esperaba error porque el hash no coincide")
	}
}

func TestObjetoInexistente(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	hashInexistente := "0000000000000000000000000000000000000000000000000000000000000001"
	_, _, err = almacen.Leer(hashInexistente)
	if err == nil {
		t.Error("se esperaba error por objeto inexistente")
	}
}

func TestDeduplicacion(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("contenido para deduplicacion")
	hash1, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar primera vez: %v", err)
	}

	hash2, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar segunda vez: %v", err)
	}

	if hash1 != hash2 {
		t.Errorf("mismo contenido deberia producir mismo hash: %q != %q", hash1, hash2)
	}

	rutaObjeto := filepath.Join(almacen.rutaRepo, "objects", hash1[:2], hash1[2:])
	info, err := os.Stat(rutaObjeto)
	if err != nil {
		t.Fatalf("el archivo del objeto deberia existir: %v", err)
	}
	if info.IsDir() {
		t.Error("la ruta deberia ser un archivo, no un directorio")
	}

	entradas, err := os.ReadDir(filepath.Join(almacen.rutaRepo, "objects", hash1[:2]))
	if err != nil {
		t.Fatalf("error al leer directorio de objetos: %v", err)
	}

	contador := 0
	for _, e := range entradas {
		if !e.IsDir() {
			contador++
		}
	}
	if contador > 1 {
		t.Errorf("hay %d archivos en el directorio de objetos, deberia haber solo 1 (deduplicacion)", contador)
	}
}

func TestCompresionRoundTrip(t *testing.T) {
	original := []byte("estos son datos que seran comprimidos y luego descomprimidos para verificar el round trip")

	comprimido, err := Comprimir(original)
	if err != nil {
		t.Fatalf("error al comprimir: %v", err)
	}
	if len(comprimido) == 0 {
		t.Error("datos comprimidos no deberian estar vacios")
	}

	descomprimido, err := Descomprimir(comprimido)
	if err != nil {
		t.Fatalf("error al descomprimir: %v", err)
	}
	if !bytes.Equal(descomprimido, original) {
		t.Error("los datos descomprimidos no coinciden con los originales")
	}
}

func TestCalcularHash(t *testing.T) {
	datos := []byte("datos para hashear")
	h1 := CalcularHash(datos)
	h2 := CalcularHash(datos)

	if h1 != h2 {
		t.Error("hash del mismo contenido deberia ser identico")
	}
	if len(h1) != 64 {
		t.Errorf("hash debe tener 64 caracteres, tiene %d", len(h1))
	}

	hDiferente := CalcularHash([]byte("datos diferentes"))
	if h1 == hDiferente {
		t.Error("contenidos diferentes deberian producir hashes diferentes")
	}

	if !VerificarHash(datos, h1) {
		t.Error("VerificarHash deberia retornar true para el hash correcto")
	}
	if VerificarHash(datos, "0000000000000000000000000000000000000000000000000000000000000001") {
		t.Error("VerificarHash deberia retornar false para hash incorrecto")
	}

	esperado := sha256Hex(datos)
	if h1 != esperado {
		t.Errorf("CalcularHash = %q, esperado %q", h1, esperado)
	}
}

func sha256Hex(datos []byte) string {
	h := sha256.Sum256(datos)
	return hex.EncodeToString(h[:])
}

func TestExiste(t *testing.T) {
	_, limpiar := prepararRepoTemporal(t)
	defer limpiar()

	almacen, err := NuevoAlmacenObjetos()
	if err != nil {
		t.Fatalf("error al crear almacen: %v", err)
	}

	contenido := []byte("objeto de prueba")
	hash, err := almacen.Guardar(dominio.TipoBlob, contenido)
	if err != nil {
		t.Fatalf("error al guardar: %v", err)
	}

	if !almacen.Existe(hash) {
		t.Error("Existe deberia retornar true para objeto guardado")
	}
	if almacen.Existe("0000000000000000000000000000000000000000000000000000000000000001") {
		t.Error("Existe deberia retornar false para objeto inexistente")
	}
	if almacen.Existe("ab") {
		t.Error("Existe deberia retornar false para hash demasiado corto")
	}
}

func TestCalculadorHashStruct(t *testing.T) {
	c := &CalculadorHash{}
	h := c.Calcular([]byte("test"))
	if len(h) != 64 {
		t.Errorf("hash de CalculadorHash debe tener 64 chars, tiene %d", len(h))
	}
	if h != CalcularHash([]byte("test")) {
		t.Error("CalculadorHash.Calcular deberia coincidir con CalcularHash")
	}
}

func TestCompresorZlibStruct(t *testing.T) {
	original := []byte("datos de prueba para compresor struct")
	c := &CompresorZlib{}

	comprimido, err := c.Comprimir(original)
	if err != nil {
		t.Fatalf("error al comprimir: %v", err)
	}

	descomprimido, err := c.Descomprimir(comprimido)
	if err != nil {
		t.Fatalf("error al descomprimir: %v", err)
	}

	if !bytes.Equal(descomprimido, original) {
		t.Error("round trip fallo para CompresorZlib struct")
	}
}
