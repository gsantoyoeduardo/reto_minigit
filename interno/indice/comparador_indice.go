package indice

type ComparadorIndice struct{}

func CompararIndices(anterior *Indice, actual *Indice) (nuevos []string, modificados []string, eliminados []string) {
	mapaAnt := make(map[string]string, len(anterior.Entradas))
	for _, e := range anterior.Entradas {
		mapaAnt[e.Ruta] = e.Hash
	}

	mapaAct := make(map[string]string, len(actual.Entradas))
	for _, e := range actual.Entradas {
		mapaAct[e.Ruta] = e.Hash
	}

	for ruta, hash := range mapaAct {
		hashAnt, existe := mapaAnt[ruta]
		if !existe {
			nuevos = append(nuevos, ruta)
		} else if hashAnt != hash {
			modificados = append(modificados, ruta)
		}
	}

	for ruta := range mapaAnt {
		if _, existe := mapaAct[ruta]; !existe {
			eliminados = append(eliminados, ruta)
		}
	}

	return
}
