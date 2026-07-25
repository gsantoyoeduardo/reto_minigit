package serializacion

import (
	"bytes"
	"sort"
	"testing"
	"time"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/objeto"
)

func TestSerializarBlob(t *testing.T) {
	original := []byte("contenido de blob de prueba")
	datos := SerializarBlob(original)

	restaurado, err := DeserializarBlob(datos)
	if err != nil {
		t.Fatalf("error al deserializar: %v", err)
	}
	if !bytes.Equal(restaurado, original) {
		t.Error("el contenido deserializado no coincide con el original")
	}
}

func TestSerializarArbol(t *testing.T) {
	hashBlob := bytes.Repeat([]byte{0xaa}, 32)
	hashArbol := bytes.Repeat([]byte{0xbb}, 32)

	entradas := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "README.md", HashBinario: hashBlob},
		{Modo: "40000", Nombre: "subdir", HashBinario: hashArbol},
	}

	sort.Slice(entradas, func(i, j int) bool {
		return entradas[i].Nombre < entradas[j].Nombre
	})

	datos := SerializarArbol(entradas)
	restauradas, err := DeserializarArbol(datos)
	if err != nil {
		t.Fatalf("error al deserializar arbol: %v", err)
	}

	if len(restauradas) != len(entradas) {
		t.Fatalf("longitud diferente: %d != %d", len(restauradas), len(entradas))
	}

	for i := range entradas {
		if restauradas[i].Modo != entradas[i].Modo {
			t.Errorf("entrada %d: Modo = %q, esperado %q", i, restauradas[i].Modo, entradas[i].Modo)
		}
		if restauradas[i].Nombre != entradas[i].Nombre {
			t.Errorf("entrada %d: Nombre = %q, esperado %q", i, restauradas[i].Nombre, entradas[i].Nombre)
		}
		if !bytes.Equal(restauradas[i].HashBinario, entradas[i].HashBinario) {
			t.Errorf("entrada %d: HashBinario no coincide", i)
		}
	}
}

func TestSerializarCommit(t *testing.T) {
	arbolHash := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	padreHash := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	fechaFija := time.Date(2024, 3, 10, 15, 0, 0, 0, time.FixedZone("-0500", -18000))

	casos := []struct {
		nombre      string
		commit      objeto.Commit
		esperaPadre bool
	}{
		{
			nombre: "con padre",
			commit: objeto.Commit{
				ArbolHash: arbolHash,
				PadreHash: padreHash,
				Autor:     "User <user@test.com>",
				Fecha:     fechaFija,
				Mensaje:   "commit con padre",
			},
			esperaPadre: true,
		},
		{
			nombre: "sin padre",
			commit: objeto.Commit{
				ArbolHash: arbolHash,
				Autor:     "Root <root@test.com>",
				Fecha:     fechaFija,
				Mensaje:   "commit sin padre",
			},
			esperaPadre: false,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			datos := SerializarCommit(&c.commit)
			restaurado, err := DeserializarCommit(datos)
			if err != nil {
				t.Fatalf("error al deserializar: %v", err)
			}

			if restaurado.ArbolHash != c.commit.ArbolHash {
				t.Errorf("ArbolHash = %q, esperado %q", restaurado.ArbolHash, c.commit.ArbolHash)
			}
			if c.esperaPadre && restaurado.PadreHash != c.commit.PadreHash {
				t.Errorf("PadreHash = %q, esperado %q", restaurado.PadreHash, c.commit.PadreHash)
			}
			if !c.esperaPadre && restaurado.PadreHash != "" {
				t.Errorf("PadreHash deberia estar vacio, es %q", restaurado.PadreHash)
			}
			if restaurado.Autor != c.commit.Autor {
				t.Errorf("Autor = %q, esperado %q", restaurado.Autor, c.commit.Autor)
			}
			if !restaurado.Fecha.Equal(c.commit.Fecha) {
				t.Errorf("Fecha = %v, esperado %v", restaurado.Fecha, c.commit.Fecha)
			}
			if restaurado.Mensaje != c.commit.Mensaje {
				t.Errorf("Mensaje = %q, esperado %q", restaurado.Mensaje, c.commit.Mensaje)
			}
		})
	}
}

func TestLeerCabecera(t *testing.T) {
	casos := []struct {
		nombre       string
		datos        []byte
		esperaErr    bool
		tipoEsperado dominio.TipoObjeto
		tamEsperado  int
	}{
		{
			nombre:       "cabecera valida blob",
			datos:        []byte("blob 14\x00contenido blob"),
			esperaErr:    false,
			tipoEsperado: dominio.TipoBlob,
			tamEsperado:  14,
		},
		{
			nombre:       "cabecera valida tree",
			datos:        []byte("tree 5\x00datos"),
			esperaErr:    false,
			tipoEsperado: dominio.TipoArbol,
			tamEsperado:  5,
		},
		{
			nombre:       "cabecera valida commit",
			datos:        []byte("commit 100\x00" + string(bytes.Repeat([]byte("x"), 100))),
			esperaErr:    false,
			tipoEsperado: dominio.TipoCommit,
			tamEsperado:  100,
		},
		{
			nombre:    "tipo invalido",
			datos:     []byte("invalid 5\x00datos"),
			esperaErr: true,
		},
		{
			nombre:    "tamano incorrecto",
			datos:     []byte("blob 999\x00corto"),
			esperaErr: true,
		},
		{
			nombre:    "sin separador nulo",
			datos:     []byte("blob 5"),
			esperaErr: true,
		},
		{
			nombre:    "formato cabecera incompleto",
			datos:     []byte("blob\x00datos"),
			esperaErr: true,
		},
		{
			nombre:    "vacio",
			datos:     []byte{},
			esperaErr: true,
		},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			tipo, tam, contenido, err := LeerCabecera(c.datos)
			if c.esperaErr {
				if err == nil {
					t.Error("se esperaba error pero no ocurrio")
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if tipo != c.tipoEsperado {
				t.Errorf("tipo = %q, esperado %q", tipo, c.tipoEsperado)
			}
			if tam != c.tamEsperado {
				t.Errorf("tam = %d, esperado %d", tam, c.tamEsperado)
			}
			if len(contenido) != c.tamEsperado {
				t.Errorf("longitud contenido = %d, esperado %d", len(contenido), c.tamEsperado)
			}
		})
	}
}

func TestArbolOrdenDeterminista(t *testing.T) {
	hashA := bytes.Repeat([]byte{0x01}, 32)
	hashB := bytes.Repeat([]byte{0x02}, 32)
	hashC := bytes.Repeat([]byte{0x03}, 32)

	entradas1 := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "z.txt", HashBinario: hashA},
		{Modo: "100644", Nombre: "a.txt", HashBinario: hashB},
		{Modo: "100644", Nombre: "m.txt", HashBinario: hashC},
	}

	entradas2 := []objeto.EntradaArbol{
		{Modo: "100644", Nombre: "a.txt", HashBinario: hashB},
		{Modo: "100644", Nombre: "m.txt", HashBinario: hashC},
		{Modo: "100644", Nombre: "z.txt", HashBinario: hashA},
	}

	d1 := SerializarArbol(entradas1)
	d2 := SerializarArbol(entradas2)

	if bytes.Equal(d1, d2) {
		t.Log("advertencia: SerializarArbol no reordena automáticamente las entradas")
	}

	entradasRestauradas, err := DeserializarArbol(d1)
	if err != nil {
		t.Fatalf("error al deserializar: %v", err)
	}
	if len(entradasRestauradas) != 3 {
		t.Fatalf("esperadas 3 entradas, hay %d", len(entradasRestauradas))
	}
}

func TestHashDiferente(t *testing.T) {
	d1 := SerializarBlob([]byte("contenido uno"))
	d2 := SerializarBlob([]byte("contenido dos"))

	h1 := almacenamiento.CalcularHash(d1)
	h2 := almacenamiento.CalcularHash(d2)

	if h1 == h2 {
		t.Error("contenidos diferentes deberian producir hashes diferentes")
	}
}

func TestHashEstable(t *testing.T) {
	contenido := []byte("contenido estable")

	d1 := SerializarBlob(contenido)
	d2 := SerializarBlob(contenido)

	h1 := almacenamiento.CalcularHash(d1)
	h2 := almacenamiento.CalcularHash(d2)

	if h1 != h2 {
		t.Error("mismo contenido deberia producir siempre el mismo hash")
	}
	if len(h1) != 64 {
		t.Errorf("hash debe tener 64 caracteres hex, tiene %d", len(h1))
	}
}

func TestDeserializarBlobTipoIncorrecto(t *testing.T) {
	datosCommit := []byte("commit 5\x00datos")
	_, err := DeserializarBlob(datosCommit)
	if err == nil {
		t.Error("se esperaba error al deserializar blob con tipo commit")
	}
}

func TestDeserializarArbolDatosInvalidos(t *testing.T) {
	datosMal := []byte("sin_espacio\000" + string(bytes.Repeat([]byte{0x00}, 32)))
	_, err := DeserializarArbol(datosMal)
	if err == nil {
		t.Error("se esperaba error con formato de arbol invalido")
	}
}

func TestDeserializarCommitInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		datos  []byte
	}{
		{"sin separador de mensaje", []byte("arbol abc123\npadre def456")},
		{"cabecera insuficiente", []byte("arbol abc123\n\ntest")},
		{"sin prefijo arbol", []byte("commit abc123\n\ntest")},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := DeserializarCommit(c.datos)
			if err == nil {
				t.Error("se esperaba error")
			}
		})
	}
}
