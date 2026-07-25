package restauracion

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"minigit/interno/almacenamiento"
	"minigit/interno/dominio"
	"minigit/interno/referencias"
	"minigit/interno/repositorio"
)

type ServicioCambioRama struct {
	almacen     *almacenamiento.AlmacenObjetos
	restaurador *RestauradorArbol
	gestorHEAD  *referencias.GestorHEAD
	gestorRamas *referencias.GestorRamas
	resolvedor  *referencias.ResolvedorReferencias
}

func NuevoServicioCambioRama(almacen *almacenamiento.AlmacenObjetos, restaurador *RestauradorArbol, gestorHEAD *referencias.GestorHEAD, gestorRamas *referencias.GestorRamas, resolvedor *referencias.ResolvedorReferencias) *ServicioCambioRama {
	return &ServicioCambioRama{
		almacen:     almacen,
		restaurador: restaurador,
		gestorHEAD:  gestorHEAD,
		gestorRamas: gestorRamas,
		resolvedor:  resolvedor,
	}
}

func (s *ServicioCambioRama) CambiarARama(nombreRama string) error {
	if !s.gestorRamas.Existe(nombreRama) {
		return dominio.ErrRamaNoEncontrada
	}

	hashDestino, err := s.resolvedor.ResolverRama(nombreRama)
	if err != nil {
		return err
	}

	commitDestino, err := s.restaurador.lectorCommit.Leer(hashDestino)
	if err != nil {
		return err
	}

	cambios, err := s.VerificarCambiosLocales()
	if err != nil {
		return err
	}
	if cambios {
		return dominio.ErrCambiosLocales
	}

	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return err
	}
	raiz := repo.Raiz

	planCreacion, err := s.restaurador.CrearPlanRestauracion(commitDestino.ArbolHash, "")
	if err != nil {
		return err
	}

	archivosDestino := make(map[string]string)
	directoriosDestino := make(map[string]bool)
	if err := s.restaurador.recolectarArbol(commitDestino.ArbolHash, "", archivosDestino, directoriosDestino); err != nil {
		return err
	}

	rutasDestino := make(map[string]bool)
	for ruta := range archivosDestino {
		rutasDestino[ruta] = true
	}
	for ruta := range directoriosDestino {
		rutasDestino[ruta] = true
	}

	planEliminacion := &PlanRestauracion{}
	var archivosAEliminar []string
	var dirsAEliminar []string

	err = filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".minigit" && d.IsDir() {
			return filepath.SkipDir
		}
		if ruta == raiz {
			return nil
		}

		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return err
		}

		if !rutasDestino[rel] {
			if d.IsDir() {
				dirsAEliminar = append(dirsAEliminar, rel)
				return filepath.SkipDir
			}
			archivosAEliminar = append(archivosAEliminar, rel)
		}

		return nil
	})
	if err != nil {
		return err
	}

	for _, ruta := range archivosAEliminar {
		planEliminacion.Agregar(PasoRestauracion{
			Accion: EliminarArchivo,
			Ruta:   filepath.Join(raiz, ruta),
		})
	}
	for _, ruta := range dirsAEliminar {
		planEliminacion.Agregar(PasoRestauracion{
			Accion: EliminarDirectorio,
			Ruta:   filepath.Join(raiz, ruta),
		})
	}

	for i := range planCreacion.Pasos {
		planCreacion.Pasos[i].Ruta = filepath.Join(raiz, planCreacion.Pasos[i].Ruta)
	}

	if err := s.restaurador.AplicarPlan(planEliminacion); err != nil {
		return err
	}
	if err := s.restaurador.AplicarPlan(planCreacion); err != nil {
		return err
	}

	if err := s.gestorHEAD.ApuntarARama(nombreRama); err != nil {
		return err
	}

	return nil
}

func (s *ServicioCambioRama) VerificarCambiosLocales() (bool, error) {
	hashActual, err := s.resolvedor.ResolverCommitActual()
	if err != nil {
		if errors.Is(err, dominio.ErrReferenciaNoEncontrada) {
			return false, nil
		}
		return false, err
	}

	commitActual, err := s.restaurador.lectorCommit.Leer(hashActual)
	if err != nil {
		return false, err
	}

	archivosCommit := make(map[string]string)
	directoriosCommit := make(map[string]bool)
	if err := s.restaurador.recolectarArbol(commitActual.ArbolHash, "", archivosCommit, directoriosCommit); err != nil {
		return false, err
	}

	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return false, err
	}
	raiz := repo.Raiz

	archivosFaltantes := make(map[string]bool)
	for ruta := range archivosCommit {
		archivosFaltantes[ruta] = true
	}

	cambios := false

	err = filepath.WalkDir(raiz, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".minigit" && d.IsDir() {
			return filepath.SkipDir
		}
		if ruta == raiz {
			return nil
		}
		if d.IsDir() {
			return nil
		}

		rel, err := filepath.Rel(raiz, ruta)
		if err != nil {
			return err
		}

		hashEsperado, existe := archivosCommit[rel]
		if !existe {
			return nil
		}

		delete(archivosFaltantes, rel)

		contenido, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}

		if almacenamiento.CalcularHashBlob(contenido) != hashEsperado {
			cambios = true
		}

		return nil
	})
	if err != nil {
		return false, err
	}

	if cambios || len(archivosFaltantes) > 0 {
		return true, nil
	}

	return false, nil
}
