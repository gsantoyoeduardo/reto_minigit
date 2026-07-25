package dominio

import (
	"bytes"
	"crypto/sha256"
	"strings"
	"testing"
)

func TestNuevoIdentificadorObjeto(t *testing.T) {
	hashValido := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

	casos := []struct {
		nombre    string
		hash      string
		esperaErr bool
	}{
		{"valido 64 chars hex", hashValido, false},
		{"corto", "abc1234", true},
		{"caracteres no hex", strings.Repeat("g", 64), true},
		{"vacío", "", true},
		{"mayusculas no permitidas", strings.Repeat("A", 64), true},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			id, err := NuevoIdentificadorObjeto(c.hash)
			if c.esperaErr {
				if err == nil {
					t.Error("se esperaba error pero no ocurrio")
				}
				if id != "" {
					t.Error("el identificador deberia ser vacio en caso de error")
				}
			} else {
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				if id.HashHex() != c.hash {
					t.Errorf("HashHex() = %q, esperado %q", id.HashHex(), c.hash)
				}
			}
		})
	}
}

func TestIdentificadorObjetoCorto(t *testing.T) {
	hashValido := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	id, err := NuevoIdentificadorObjeto(hashValido)
	if err != nil {
		t.Fatal(err)
	}

	corto := id.Corto()
	if len(corto) != 7 {
		t.Errorf("Corto() retorno %d caracteres, esperado 7", len(corto))
	}
	esperado := hashValido[:7]
	if corto != esperado {
		t.Errorf("Corto() = %q, esperado %q", corto, esperado)
	}
}

func TestHexABinario(t *testing.T) {
	hashHex := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

	bin, err := HexABinario(hashHex)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(bin) != sha256.Size {
		t.Errorf("longitud binaria = %d, esperado %d", len(bin), sha256.Size)
	}

	vueltaHex := BinarioAHex(bin)
	if vueltaHex != hashHex {
		t.Errorf("ida y vuelta: %q != %q", vueltaHex, hashHex)
	}
}

func TestBinarioAHex(t *testing.T) {
	datos := []byte("hello world")
	hash := sha256.Sum256(datos)
	hex := BinarioAHex(hash[:])

	if len(hex) != LongitudHashHex {
		t.Errorf("longitud hex = %d, esperado %d", len(hex), LongitudHashHex)
	}

	bin, err := HexABinario(hex)
	if err != nil {
		t.Fatalf("error al convertir de vuelta: %v", err)
	}
	if !bytes.Equal(bin, hash[:]) {
		t.Error("los bytes no coinciden despues de ida y vuelta")
	}
}

func TestDirectorioObjetos(t *testing.T) {
	hashValido := "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	id, err := NuevoIdentificadorObjeto(hashValido)
	if err != nil {
		t.Fatal(err)
	}

	dir := id.DirectorioObjetos()
	if dir != "9f" {
		t.Errorf("DirectorioObjetos() = %q, esperado %q", dir, "9f")
	}

	nombre := id.NombreArchivo()
	esperado := "86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
	if nombre != esperado {
		t.Errorf("NombreArchivo() = %q, esperado %q", nombre, esperado)
	}
}
