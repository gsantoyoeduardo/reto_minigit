package consola

import (
	"minigit/interno/almacenamiento"
	"minigit/interno/arboles"
	"minigit/interno/comandos"
	"minigit/interno/commits"
	"minigit/interno/estado"
	"minigit/interno/historial"
	"minigit/interno/referencias"
	"minigit/interno/restauracion"
)

type Aplicacion struct {
	inicializado       bool
	inicializarComando *comandos.ComandoInicializar
	crearObjeto        *comandos.ComandoCrearObjeto
	mostrarObjeto      *comandos.ComandoMostrarObjeto
	escribirArbol      *comandos.ComandoEscribirArbol
	listarArbol        *comandos.ComandoListarArbol
	agregar            *comandos.ComandoAgregar
	confirmar          *comandos.ComandoConfirmar
	historial          *comandos.ComandoHistorial
	estado             *comandos.ComandoEstado
	rama               *comandos.ComandoRama
	cambiarRama        *comandos.ComandoCambiarRama
}

func NuevaAplicacion() *Aplicacion {
	return &Aplicacion{
		inicializarComando: &comandos.ComandoInicializar{},
	}
}

func (a *Aplicacion) inicializar() error {
	if a.inicializado {
		return nil
	}

	almacen, err := almacenamiento.NuevoAlmacenObjetos()
	if err != nil {
		return err
	}

	constructorArbol := arboles.NuevoConstructorArbol(almacen)
	lectorArbol := arboles.NuevoLectorArbol(almacen)
	lectorCommit := commits.NuevoLectorCommit(almacen)

	gestorHEAD, err := referencias.NuevoGestorHEAD()
	if err != nil {
		return err
	}

	gestorRamas, err := referencias.NuevoGestorRamas()
	if err != nil {
		return err
	}

	resolvedor, err := referencias.NuevoResolvedorReferencias()
	if err != nil {
		return err
	}

	consultorHistorial := historial.NuevoConsultorHistorial(almacen, lectorCommit)

	calculadorEstado := estado.NuevoCalculadorEstado(almacen, lectorCommit, lectorArbol, resolvedor)

	restaurador := restauracion.NuevoRestauradorArbol(almacen, lectorCommit, lectorArbol)
	servicioCambio := restauracion.NuevoServicioCambioRama(almacen, restaurador, gestorHEAD, gestorRamas, resolvedor)

	a.crearObjeto = comandos.NuevoComandoCrearObjeto(almacen)
	a.mostrarObjeto = comandos.NuevoComandoMostrarObjeto(almacen)
	a.escribirArbol = comandos.NuevoComandoEscribirArbol(constructorArbol)
	a.listarArbol = comandos.NuevoComandoListarArbol(lectorArbol)
	a.agregar = comandos.NuevoComandoAgregar(almacen)
	a.confirmar = comandos.NuevoComandoConfirmar(almacen, lectorCommit, gestorHEAD)
	a.historial = comandos.NuevoComandoHistorial(consultorHistorial)
	a.estado = comandos.NuevoComandoEstado(calculadorEstado)
	a.rama = comandos.NuevoComandoRama(gestorRamas, resolvedor)
	a.cambiarRama = comandos.NuevoComandoCambiarRama(servicioCambio)
	a.inicializado = true

	return nil
}
