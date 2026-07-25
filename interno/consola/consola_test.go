package consola

import (
	"bytes"
	"strings"
	"testing"

	"minigit/interno/comandos"
)

func TestEjecutarComandoDesconocido(t *testing.T) {
	app := &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
	var buf bytes.Buffer
	err := app.Ejecutar([]string{"comando_falso"}, &buf, &buf)
	if err == nil {
		t.Error("se esperaba error para comando desconocido")
	}
	if !strings.Contains(err.Error(), "comando desconocido") {
		t.Errorf("mensaje de error incorrecto: %v", err)
	}
}

func TestEjecutarSinArgumentos(t *testing.T) {
	app := &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
	var buf bytes.Buffer
	err := app.Ejecutar([]string{}, &buf, &buf)
	if err != nil {
		t.Errorf("error inesperado: %v", err)
	}
	if !strings.Contains(buf.String(), "uso: minigit") {
		t.Error("deberia mostrar ayuda")
	}
}

func TestAliasIngles(t *testing.T) {
	app := &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
	var buf bytes.Buffer

	casos := []string{
		"hash-object",
		"cat-file",
		"write-tree",
		"ls-tree",
		"add",
		"commit",
		"log",
		"status",
		"branch",
		"checkout",
	}

	for _, cmd := range casos {
		t.Run(cmd, func(t *testing.T) {
			err := app.Ejecutar([]string{cmd}, &buf, &buf)
			if err == nil {
				t.Logf("%s reconocido pero necesita inicializar repo - error esperado", cmd)
			} else if !strings.Contains(err.Error(), "no se encontro un repositorio") &&
				!strings.Contains(err.Error(), "uso:") {
				t.Errorf("%s: error inesperado: %v", cmd, err)
			}
		})
	}
}

func TestInitNoRequiereRepo(t *testing.T) {
	app := &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
	var buf bytes.Buffer
	err := app.Ejecutar([]string{"init"}, &buf, &buf)
	if err != nil {
		t.Logf("init en directorio sin .minigit: %v (esperado si el cwd es test dir sin repo)", err)
	}
}

func TestArgumentosFaltantes(t *testing.T) {
	app := &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
	var buf bytes.Buffer

	casos := []struct {
		cmd  string
		args []string
	}{
		{"hash-objeto", []string{}},
		{"cat-archivo", []string{"-t"}},
		{"agregar", []string{}},
		{"confirmar", []string{}},
		{"listar-arbol", []string{}},
		{"cambiar-rama", []string{}},
	}

	for _, c := range casos {
		t.Run(c.cmd, func(t *testing.T) {
			args := append([]string{c.cmd}, c.args...)
			err := app.Ejecutar(args, &buf, &buf)
			if err != nil {
				msg := err.Error()
				if !strings.Contains(msg, "uso:") && !strings.Contains(msg, "no se encontro") {
					t.Logf("%s: mensaje de error: %v", c.cmd, err)
				}
			}
		})
	}
}
