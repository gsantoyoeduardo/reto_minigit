package almacenamiento

import (
	"fmt"

	"minigit/interno/dominio"
)

type VerificadorObjetos struct {
	almacen *AlmacenObjetos
}

func NuevoVerificadorObjetos(almacen *AlmacenObjetos) *VerificadorObjetos {
	return &VerificadorObjetos{almacen: almacen}
}

func (v *VerificadorObjetos) VerificarIntegridad(hashHex string) error {
	tipo, contenido, err := v.almacen.Leer(hashHex)
	if err != nil {
		return err
	}

	if err := tipo.Validar(); err != nil {
		return err
	}

	encabezado := fmt.Sprintf("%s %d\000", tipo, len(contenido))
	datos := append([]byte(encabezado), contenido...)

	if !VerificarHash(datos, hashHex) {
		return fmt.Errorf("%w: el hash del objeto %s no coincide con los datos", dominio.ErrHashNoCoincide, hashHex[:7])
	}

	return nil
}

func (v *VerificadorObjetos) VerificarExistencia(hashHex string) error {
	if !v.almacen.Existe(hashHex) {
		return fmt.Errorf("%w: %s", dominio.ErrObjetoNoEncontrado, hashHex[:7])
	}
	return nil
}
