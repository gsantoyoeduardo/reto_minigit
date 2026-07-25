package objeto

import (
	"fmt"
	"os"
	"os/user"
	"time"
)

type Commit struct {
	Hash      string
	ArbolHash string
	PadreHash string
	Autor     string
	Fecha     time.Time
	Mensaje   string
}

func (c *Commit) Serializar() []byte {
	var datos string
	datos += fmt.Sprintf("arbol %s\n", c.ArbolHash)
	if c.PadreHash != "" {
		datos += fmt.Sprintf("padre %s\n", c.PadreHash)
	}
	datos += fmt.Sprintf("autor %s %s\n", c.Autor, c.Fecha.Format("2006-01-02 15:04:05 -0700"))
	datos += fmt.Sprintf("\n%s", c.Mensaje)
	return []byte(datos)
}

func CrearCommit(arbolHash string, padreHash string, mensaje string) (*Commit, error) {
	if mensaje == "" {
		return nil, fmt.Errorf("el commit debe tener un mensaje")
	}

	autor := obtenerAutor()

	return &Commit{
		ArbolHash: arbolHash,
		PadreHash: padreHash,
		Autor:     autor,
		Fecha:     time.Now(),
		Mensaje:   mensaje,
	}, nil
}

func obtenerAutor() string {
	nombre := os.Getenv("MINIGIT_AUTHOR_NAME")
	email := os.Getenv("MINIGIT_AUTHOR_EMAIL")

	if nombre == "" {
		usuario, err := user.Current()
		if err == nil {
			nombre = usuario.Username
		} else {
			nombre = "desconocido"
		}
	}

	if email == "" {
		email = "usuario@minigit.local"
	}

	return fmt.Sprintf("%s <%s>", nombre, email)
}
