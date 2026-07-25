package restauracion

import (
	"os"
	"path/filepath"

	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/commits"
	"minigit/interno/dominio"
	"minigit/interno/repositorio"
)

type RestauradorArbol struct {
	almacen      *almacenamiento.AlmacenObjetos
	lectorCommit *commits.LectorCommit
	lectorArbol  *arboles.LectorArbol
}

func NuevoRestauradorArbol(almacen *almacenamiento.AlmacenObjetos, lectorCommit *commits.LectorCommit, lectorArbol *arboles.LectorArbol) *RestauradorArbol {
	return &RestauradorArbol{
		almacen:      almacen,
		lectorCommit: lectorCommit,
		lectorArbol:  lectorArbol,
	}
}

func (r *RestauradorArbol) RestaurarCommit(hashCommit string) error {
	commit, err := r.lectorCommit.Leer(hashCommit)
	if err != nil {
		return err
	}

	plan, err := r.CrearPlanRestauracion(commit.ArbolHash, "")
	if err != nil {
		return err
	}

	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return err
	}
	for i := range plan.Pasos {
		plan.Pasos[i].Ruta = filepath.Join(repo.Raiz, plan.Pasos[i].Ruta)
	}

	return r.AplicarPlan(plan)
}

func (r *RestauradorArbol) CrearPlanRestauracion(hashArbol string, prefijo string) (*PlanRestauracion, error) {
	entradas, err := r.lectorArbol.LeerEntradas(hashArbol)
	if err != nil {
		return nil, err
	}

	plan := &PlanRestauracion{}

	for _, entrada := range entradas {
		var ruta string
		if prefijo == "" {
			ruta = entrada.Nombre
		} else {
			ruta = filepath.Join(prefijo, entrada.Nombre)
		}

		if entrada.Modo == "40000" {
			plan.Agregar(PasoRestauracion{
				Accion: CrearDirectorio,
				Ruta:   ruta,
			})

			hashHex := dominio.BinarioAHex(entrada.HashBinario)
			subPlan, err := r.CrearPlanRestauracion(hashHex, ruta)
			if err != nil {
				return nil, err
			}
			for _, paso := range subPlan.Pasos {
				plan.Agregar(paso)
			}
		} else {
			hashHex := dominio.BinarioAHex(entrada.HashBinario)
			_, contenido, err := r.almacen.Leer(hashHex)
			if err != nil {
				return nil, err
			}

			plan.Agregar(PasoRestauracion{
				Accion:    CrearArchivo,
				Ruta:      ruta,
				Contenido: contenido,
			})
		}
	}

	return plan, nil
}

func (r *RestauradorArbol) AplicarPlan(plan *PlanRestauracion) error {
	var ultimoErr error
	for _, paso := range plan.Pasos {
		switch paso.Accion {
		case CrearArchivo:
			dir := filepath.Dir(paso.Ruta)
			if err := os.MkdirAll(dir, 0755); err != nil {
				ultimoErr = err
				continue
			}
			if err := os.WriteFile(paso.Ruta, paso.Contenido, 0644); err != nil {
				ultimoErr = err
				continue
			}
		case CrearDirectorio:
			if err := os.MkdirAll(paso.Ruta, 0755); err != nil {
				ultimoErr = err
				continue
			}
		case EliminarArchivo:
			if err := os.Remove(paso.Ruta); err != nil && !os.IsNotExist(err) {
				ultimoErr = err
				continue
			}
		case EliminarDirectorio:
			if err := os.RemoveAll(paso.Ruta); err != nil && !os.IsNotExist(err) {
				ultimoErr = err
				continue
			}
		}
	}
	return ultimoErr
}

func (r *RestauradorArbol) recolectarArbol(hashArbol string, prefijo string, archivos map[string]string, directorios map[string]bool) error {
	entradas, err := r.lectorArbol.LeerEntradas(hashArbol)
	if err != nil {
		return err
	}

	for _, entrada := range entradas {
		var ruta string
		if prefijo == "" {
			ruta = entrada.Nombre
		} else {
			ruta = filepath.Join(prefijo, entrada.Nombre)
		}

		if entrada.Modo == "40000" {
			directorios[ruta] = true
			hashHex := dominio.BinarioAHex(entrada.HashBinario)
			if err := r.recolectarArbol(hashHex, ruta, archivos, directorios); err != nil {
				return err
			}
		} else {
			archivos[ruta] = dominio.BinarioAHex(entrada.HashBinario)
		}
	}

	return nil
}
