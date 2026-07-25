package referencias

import (
	"strings"

	"minigit/interno/repositorio"
)

type ResolvedorReferencias struct {
	gestorHEAD  *GestorHEAD
	gestorRamas *GestorRamas
}

func NuevoResolvedorReferencias() (*ResolvedorReferencias, error) {
	repo, err := repositorio.LocalizarRepositorio()
	if err != nil {
		return nil, err
	}
	return &ResolvedorReferencias{
		gestorHEAD:  &GestorHEAD{repo: repo},
		gestorRamas: &GestorRamas{repo: repo},
	}, nil
}

func (r *ResolvedorReferencias) ResolverCommitActual() (string, error) {
	return r.gestorHEAD.Resolver()
}

func (r *ResolvedorReferencias) ResolverRama(nombreRama string) (string, error) {
	return r.gestorRamas.Leer(nombreRama)
}

func (r *ResolvedorReferencias) ObtenerRamaActual() (string, error) {
	ref, err := r.gestorHEAD.Leer()
	if err != nil {
		return "", err
	}
	prefijo := "ref: refs/heads/"
	if strings.HasPrefix(ref, prefijo) {
		return strings.TrimPrefix(ref, prefijo), nil
	}
	return "", nil
}
