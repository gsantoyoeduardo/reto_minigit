package objeto

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestSerializarCommit(t *testing.T) {
	arbolHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	fechaFija := time.Date(2024, 1, 15, 12, 0, 0, 0, time.FixedZone("+0100", 3600))

	casos := []struct {
		nombre   string
		commit   Commit
		contiene []string
		noCont   []string
	}{
		{
			nombre: "con padre",
			commit: Commit{
				ArbolHash: arbolHash,
				PadreHash: "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
				Autor:     "Tester <test@minigit.local>",
				Fecha:     fechaFija,
				Mensaje:   "commit inicial",
			},
			contiene: []string{"arbol " + arbolHash, "padre 2cf24dba", "autor Tester <test@minigit.local>", "commit inicial"},
			noCont:   []string{},
		},
		{
			nombre: "sin padre",
			commit: Commit{
				ArbolHash: arbolHash,
				Autor:     "Dev <dev@minigit.local>",
				Fecha:     fechaFija,
				Mensaje:   "primer commit",
			},
			contiene: []string{"arbol " + arbolHash, "autor Dev <dev@minigit.local>", "primer commit"},
			noCont:   []string{"padre"},
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			datos := c.commit.Serializar()
			texto := string(datos)

			for _, s := range c.contiene {
				if !strings.Contains(texto, s) {
					t.Errorf("el texto serializado debe contener %q, no se encontro", s)
				}
			}
			for _, s := range c.noCont {
				if strings.Contains(texto, s) {
					t.Errorf("el texto serializado NO debe contener %q", s)
				}
			}

			if !strings.Contains(texto, "\n\n") {
				t.Error("falta separador de mensaje (doble salto de linea)")
			}
		})
	}
}

func TestSerializarArbol(t *testing.T) {
	vacio := &Arbol{Entradas: nil}
	datosVacio := vacio.Serializar()
	if len(datosVacio) != 0 {
		t.Errorf("arbol vacio serializado deberia tener 0 bytes, tiene %d", len(datosVacio))
	}

	unaEntrada := &Arbol{
		Entradas: []EntradaArbol{
			{
				Modo:        "100644",
				Nombre:      "README.md",
				HashBinario: bytes.Repeat([]byte{0xab}, 32),
			},
		},
	}
	datosUna := unaEntrada.Serializar()
	if len(datosUna) == 0 {
		t.Error("arbol con una entrada no deberia serializar vacio")
	}
	if !bytes.Contains(datosUna, []byte("100644 README.md\000")) {
		t.Error("arbol serializado no contiene encabezado esperado")
	}

	varias := &Arbol{
		Entradas: []EntradaArbol{
			{Modo: "100644", Nombre: "b.txt", HashBinario: bytes.Repeat([]byte{0x01}, 32)},
			{Modo: "100644", Nombre: "a.txt", HashBinario: bytes.Repeat([]byte{0x02}, 32)},
			{Modo: "40000", Nombre: "subdir", HashBinario: bytes.Repeat([]byte{0x03}, 32)},
		},
	}
	datosVarias := varias.Serializar()
	if !bytes.Contains(datosVarias, []byte("b.txt")) {
		t.Error("faltan entradas de b.txt en arbol serializado")
	}
	if !bytes.Contains(datosVarias, []byte("a.txt")) {
		t.Error("faltan entradas de a.txt en arbol serializado")
	}
	if !bytes.Contains(datosVarias, []byte("subdir")) {
		t.Error("faltan entradas de subdir en arbol serializado")
	}
	if len(datosVarias) == 0 {
		t.Error("arbol con varias entradas deberia tener datos")
	}
}

func TestCrearCommitSinMensaje(t *testing.T) {
	arbolHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	commit, err := CrearCommit(arbolHash, "", "")
	if err == nil {
		t.Error("se esperaba error por mensaje vacio")
	}
	if commit != nil {
		t.Error("el commit deberia ser nil en caso de error")
	}
}

func TestCommitDeterminista(t *testing.T) {
	arbolHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	padreHash := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	fechaFija := time.Date(2024, 6, 1, 10, 30, 0, 0, time.UTC)
	autor := "Test <test@test.com>"
	mensaje := "mensaje fijo"

	c1 := Commit{
		ArbolHash: arbolHash,
		PadreHash: padreHash,
		Autor:     autor,
		Fecha:     fechaFija,
		Mensaje:   mensaje,
	}
	c2 := Commit{
		ArbolHash: arbolHash,
		PadreHash: padreHash,
		Autor:     autor,
		Fecha:     fechaFija,
		Mensaje:   mensaje,
	}

	d1 := c1.Serializar()
	d2 := c2.Serializar()

	if !bytes.Equal(d1, d2) {
		t.Error("mismos inputs deberian producir mismos bytes serializados")
	}
}

func TestCrearCommitValido(t *testing.T) {
	arbolHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	commit, err := CrearCommit(arbolHash, "", "commit de prueba")
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if commit == nil {
		t.Fatal("commit no deberia ser nil")
	}
	if commit.ArbolHash != arbolHash {
		t.Errorf("ArbolHash = %q, esperado %q", commit.ArbolHash, arbolHash)
	}
	if commit.Mensaje != "commit de prueba" {
		t.Errorf("Mensaje = %q, esperado %q", commit.Mensaje, "commit de prueba")
	}
	if commit.Autor == "" {
		t.Error("Autor no deberia estar vacio")
	}
	if commit.PadreHash != "" {
		t.Errorf("PadreHash deberia estar vacio, es %q", commit.PadreHash)
	}
}

func TestBlobCrear(t *testing.T) {
	contenido := []byte("contenido de blob")
	blob := CrearBlob(contenido)
	if blob == nil {
		t.Fatal("blob no deberia ser nil")
	}
	if !bytes.Equal(blob.Contenido, contenido) {
		t.Error("el contenido del blob no coincide")
	}
	if blob.Hash != "" {
		t.Error("Hash en CrearBlob deberia estar vacio inicialmente")
	}
}

func TestEntradaArbol(t *testing.T) {
	hashBin := bytes.Repeat([]byte{0xab}, 32)
	entrada := EntradaArbol{
		Modo:        "100644",
		Nombre:      "archivo.go",
		HashBinario: hashBin,
	}

	if entrada.Modo != "100644" {
		t.Errorf("Modo = %q, esperado 100644", entrada.Modo)
	}
	if entrada.Nombre != "archivo.go" {
		t.Errorf("Nombre = %q, esperado archivo.go", entrada.Nombre)
	}
	if !bytes.Equal(entrada.HashBinario, hashBin) {
		t.Error("HashBinario no coincide")
	}
}
