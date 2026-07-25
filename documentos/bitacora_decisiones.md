# Bitacora de decisiones de diseno - MiniGit

Este documento registra las decisiones tecnicas tomadas durante el desarrollo de MiniGit, organizadas por fases. Cada entrada documenta el contexto, las alternativas evaluadas y la justificacion de la decision final.

---

## Fase 0: Seleccion de tecnologias base

### Decision 1: SHA-256 como algoritmo de hash

- **Fecha:** Fase inicial de diseno
- **Problema:** Seleccionar el algoritmo de hash criptografico para direccionar objetos por contenido
- **Decision tomada:** Usar SHA-256
- **Alternativas evaluadas:**
  - SHA-1 (como Git original): Vulnerable a ataques de colision (SHAttered, 2017). Git migro a SHA-256 en su transicion "Git 2.0"
  - BLAKE3: Excelente rendimiento pero menos respaldo en ecosistemas de control de versiones
  - SHA-512: Produce hashes mas largos (128 caracteres hex), mayor consumo de espacio en disco
- **Razon tecnica:** SHA-256 ofrece 256 bits de seguridad, es el estandar recomendado por NIST, tiene soporte nativo en Go (`crypto/sha256`), y produce hashes de 64 caracteres hexadecimales que son razonablemente compactos para rutas de archivo
- **Impacto:**
  - Hashes de 64 caracteres (vs 40 de SHA-1)
  - Cada entrada de arbol consume 32 bytes para el hash binario
  - Nombres de directorios en `objects/` usan 2 caracteres de prefijo
  - Configuracion registra `formatoObjetos = sha256`

### Decision 2: Lenguaje Go 1.22

- **Fecha:** Fase inicial de diseno
- **Problema:** Seleccionar el lenguaje de implementacion
- **Decision tomada:** Go 1.22
- **Alternativas evaluadas:**
  - Rust: Mayor rendimiento pero curva de aprendizaje mas pronunciada
  - Python: Desarrollo rapido pero menor rendimiento y sin compilacion a binario nativo
  - C: Maximo rendimiento pero gestion manual de memoria propensa a errores
- **Razon tecnica:** Go ofrece compilacion a binario nativo, gestion automatica de memoria, biblioteca estandar completa (zlib, crypto, filepath), y excelente soporte para concurrencia. La version 1.22 es la minima requerida por `go.mod`
- **Impacto:** Binario unico sin dependencias externas, distribucion sencilla, compilacion cruzada

---

## Fase 1: Formato de objetos

### Decision 3: Formato de cabecera `tipo tamano\0`

- **Fecha:** Fase de diseno de serializacion
- **Problema:** Definir el formato binario de los objetos para almacenamiento
- **Decision tomada:** Cabecera en texto `tipo tamano\0` seguida del contenido
- **Alternativas evaluadas:**
  - Formato binario puro con longitud en bytes (4 bytes fijos): Menos legible para depuracion
  - Sin cabecera, solo hash en ruta: Imposible verificar el tipo y tamano sin metadatos externos
  - Formato JSON/MessagePack: Mayor complejidad, requiere parser adicional
- **Razon tecnica:** Este formato esta inspirado en Git y es auto-descriptivo. La cabecera en texto permite inspeccion rapida (el tipo y tamano son legibles antes del byte nulo). El separador nulo (\0) no puede aparecer en nombres de tipos ni en numeros, garantizando que no haya ambiguedad
- **Impacto:**
  - La funcion `LeerCabecera` en `serializacion/lector_cabecera.go:12` parsea el formato
  - Todos los objetos comparten el mismo formato de cabecera
  - El hash se calcula sobre cabecera + contenido, garantizando integridad completa

### Decision 4: Formato de arbol con entradas ordenadas

- **Fecha:** Fase de diseno de serializacion
- **Problema:** Como serializar la lista de entradas de un arbol para que arboles equivalentes produzcan el mismo hash
- **Decision tomada:** Formato `modo nombre\0` + 32 bytes hash binario, entradas ordenadas alfabeticamente por nombre
- **Alternativas evaluadas:**
  - Orden de insercion: Arboles identicos con orden de insercion diferente producirian hashes diferentes, rompiendo la deduplicacion
  - Hash del nombre como clave: Innecesariamente complejo cuando el orden lexicografico es suficiente
  - JSON: Legible pero ineficiente en espacio y requiere parsing mas complejo
- **Razon tecnica:** El orden lexicografico por nombre garantiza determinismo: dos directorios con los mismos archivos siempre produciran el mismo arbol y por tanto el mismo hash. El hash binario de 32 bytes (SHA-256) ocupa el espacio justo sin desperdicio. El byte nulo separa el nombre del hash de forma no ambigua
- **Impacto:**
  - `sort.Slice` en `objeto/arbol.go:108` y `arboles/constructor_arbol.go:110` garantiza el orden
  - `DeserializarArbol` en `serializacion/serializador_arbol.go:22` parsea el formato
  - Modos: `100644` para blob (archivo), `40000` para tree (directorio)

### Decision 5: Formato de commit con campos fijos en orden

- **Fecha:** Fase de diseno de serializacion
- **Problema:** Definir el formato de serializacion de commits
- **Decision tomada:** Campos fijos en orden (`arbol`, `padre` opcional, `autor`), separador de mensaje con doble salto de linea
- **Alternativas evaluadas:**
  - Formato JSON: Mas facil de parsear pero menos compatible con herramientas Git existentes
  - Campos con prefijos numericos: Menos legible para depuracion manual
  - YAML: Requiere biblioteca externa, mas pesado
- **Razon tecnica:** El formato `clave valor\n` es simple de serializar y deserializar, legible por humanos, y compatible con el ecosistema Git. El doble salto de linea (`\n\n`) como separador del mensaje permite que el mensaje contenga saltos de linea sin ambiguedad. El campo `padre` es opcional para soportar el commit inicial
- **Impacto:**
  - `SerializarCommit` en `serializacion/serializador_commit.go:11` genera el formato
  - `DeserializarCommit` en `serializacion/serializador_commit.go:23` lo parsea
  - Fecha en formato `2006-01-02 15:04:05 -0700`

---

## Fase 2: Almacenamiento fisico

### Decision 6: Compresion zlib con nivel por defecto

- **Fecha:** Fase de diseno de almacenamiento
- **Problema:** Como almacenar objetos en disco de forma eficiente
- **Decision tomada:** Comprimir con zlib usando el nivel de compresion por defecto
- **Alternativas evaluadas:**
  - Sin compresion: Archivos mas grandes, desperdicio de espacio
  - gzip: Similar a zlib pero con cabeceras adicionales innecesarias
  - LZ4/Zstandard: Mejor velocidad pero no esta en la biblioteca estandar de Go
- **Razon tecnica:** zlib esta disponible en la biblioteca estandar de Go (`compress/zlib`), ofrece buena relacion de compresion para texto y codigo fuente, y es el mismo algoritmo usado por Git. El nivel por defecto equilibra velocidad y compresion
- **Impacto:**
  - `compresor_zlib.go` encapsula las operaciones de compresion/descompresion
  - Cada objeto se comprime antes de escribir y se descomprime al leer
  - La verificacion de hash se hace sobre datos sin comprimir

### Decision 7: Hash SHA-256 sobre cabecera + contenido completo

- **Fecha:** Fase de diseno de almacenamiento
- **Problema:** Sobre que datos exactamente se calcula el hash que identifica un objeto
- **Decision tomada:** SHA-256 sobre `tipo tamano\0contenido` (cabecera + contenido sin comprimir)
- **Alternativas evaluadas:**
  - Hash solo del contenido: No distingue entre un blob y un tree con el mismo contenido binario
  - Hash de datos comprimidos: El hash cambiaria si cambia la implementacion de compresion
  - Incluir metadatos adicionales: Innecesario, los metadatos van en el contenido (arbol, commit)
- **Razon tecnica:** Incluir la cabecera en el calculo del hash garantiza que objetos de distinto tipo con el mismo contenido tengan hashes diferentes. Hacerlo sobre datos sin comprimir hace que el hash sea independiente del algoritmo de compresion, permitiendo cambiar la compresion en el futuro sin invalidar objetos existentes
- **Impacto:**
  - `CalculadorHash` en `almacenamiento/calculador_hash.go:14` implementa el calculo
  - `VerificarIntegridad` en `almacenamiento/verificador_objetos.go:17` reconstruye los datos y recalcula el hash para verificacion
  - El mismo algoritmo se replica en `calcularHashBlob` en `estado/calculador_estado.go:215` y `restauracion/servicio_cambio_rama.go:230`

---

## Fase 3: Indice y area de preparacion

### Decision 8: Formato del indice en texto plano `HASH RUTA\n`

- **Fecha:** Fase de diseno del indice
- **Problema:** Como almacenar el area de preparacion (staging)
- **Decision tomada:** Archivo de texto plano con formato `HASH RUTA\n`
- **Alternativas evaluadas:**
  - Formato binario con offsets fijos: Menos legible, mas propenso a errores de parsing
  - Base de datos SQLite: Excesivamente complejo para almacenar una lista simple de pares hash-ruta
  - Archivo binario con indices: Dificil de depurar manualmente
- **Razon tecnica:** El formato de texto plano es simple, legible, facil de depurar, y suficiente para la carga esperada (cientos o miles de archivos). La simplicidad del formato reduce la superficie de bugs. El orden alfabetico por ruta permite comparacion eficiente entre el indice y el arbol del commit
- **Impacto:**
  - `CargarIndice` en `indice/almacen_indice.go:23` parsea el archivo con `bufio.Scanner`
  - `Guardar` en `indice/almacen_indice.go:62` escribe ordenado con archivo temporal + rename
  - Cada linea es `hash_64_hex ruta\n`

---

## Fase 4: Referencias y ramas

### Decision 9: HEAD simbolico con formato `ref: refs/heads/rama`

- **Fecha:** Fase de diseno de referencias
- **Problema:** Como representar la referencia a la rama actual
- **Decision tomada:** HEAD contiene `ref: refs/heads/rama` (referencia simbolica)
- **Alternativas evaluadas:**
  - HEAD apunta directamente al commit: No habria forma de saber en que rama se esta; los commits no avanzarian la rama automaticamente
  - Enlace simbolico del sistema de archivos: No portable (Windows no soporta symlinks nativamente sin permisos especiales)
  - Archivo separado `CURRENT_BRANCH`: Fragmentacion innecesaria de la configuracion
- **Razon tecnica:** El formato `ref: refs/heads/rama` permite:
  - Saber que rama esta activa sin buscar en todas las referencias
  - Resolver el commit actual siguiendo la indireccion: HEAD -> rama -> commit
  - Al hacer commit, actualizar automaticamente la referencia de la rama (no HEAD directamente)
  - Cambiar de rama modificando solo HEAD (no las referencias de rama)
- **Impacto:**
  - `GestorHEAD.Resolver()` en `referencias/gestor_head.go:35` resuelve la indireccion
  - `GestorHEAD.Escribir()` en `referencias/gestor_head.go:55` actualiza la rama activa
  - `GestorHEAD.ApuntarARama()` en `referencias/gestor_head.go:68` cambia HEAD a otra rama
  - `ResolvedorReferencias.ObtenerRamaActual()` extrae el nombre de rama de HEAD

### Decision 10: Nombres de rama validados con regex

- **Fecha:** Fase de diseno de referencias
- **Problema:** Que caracteres y formato deben permitirse en nombres de rama
- **Decision tomada:** Regex `^[a-zA-Z0-9][a-zA-Z0-9_\-.]*$`, sin barras ni espacios
- **Alternativas evaluadas:**
  - Nombres con `/` (como `feature/nueva`): Requieren crear subdirectorios en `refs/heads/`, complejidad adicional
  - Nombres con cualquier caracter imprimible: Riesgo de seguridad (inyeccion de rutas, caracteres especiales en sistema de archivos)
  - Sin validacion: Propenso a errores
- **Razon tecnica:** Restringir nombres a caracteres alfanumericos, guiones, guiones bajos y puntos garantiza compatibilidad con todos los sistemas de archivos. El primer caracter debe ser alfanumerico para evitar nombres que empiecen con `.` o `-`. La prohibicion de barras evita la necesidad de manejar jerarquias de directorios en `refs/heads/`
- **Impacto:**
  - `nombreRamaRegex` en `referencias/gestor_ramas.go:17` define la validacion
  - `validarNombre()` en `referencias/gestor_ramas.go:27` aplica la validacion
  - Errores: `ErrNombreRamaInvalido` para nombres no permitidos, `ErrRamaExistente` para duplicados

### Decision 11: Escritura atomica para referencias e indice

- **Fecha:** Fase de diseno de referencias
- **Problema:** Como prevenir corrupcion de datos si el programa falla durante la escritura
- **Decision tomada:** Archivo temporal + rename atomico (`escrituraAtomica`)
- **Alternativas evaluadas:**
  - Escritura directa: Si el programa falla a mitad de escritura, el archivo queda corrupto
  - Journaling/WAL: Excesivamente complejo para archivos que contienen una sola linea
  - Bloqueo de archivos: No previene corrupcion por fallos del sistema
- **Razon tecnica:** La secuencia `WriteFile(tmp) + Rename(tmp, destino)` es atomica en la mayoria de sistemas de archivos modernos. Si el programa falla antes del rename, solo queda un archivo temporal que no afecta la operacion. Si falla durante el rename, el sistema de archivos garantiza que el destino queda en su estado anterior o en el nuevo, nunca en un estado intermedio
- **Impacto:**
  - `escrituraAtomica` en `referencias/gestor_head.go:73` implementa la tecnica
  - Usada para: `HEAD`, referencias de ramas (`refs/heads/*`), e indice (`index`)
  - Archivos temporales con extension `.tmp`

---

## Fase 5: Operaciones de checkout

### Decision 12: Verificar cambios locales antes de cambiar de rama

- **Fecha:** Fase de diseno de cambio de rama
- **Problema:** Que hacer si el usuario intenta cambiar de rama con cambios sin guardar en el directorio de trabajo
- **Decision tomada:** Verificar cambios locales y rechazar el checkout si hay modificaciones no guardadas
- **Alternativas evaluadas:**
  - Sobrescribir sin preguntar: Perdida de datos del usuario, experiencia inaceptable
  - Guardar cambios automaticamente (stash): Requiere implementar stash, fuera del alcance actual
  - Preguntar interactivamente: Requiere entrada de usuario, MiniGit es una herramienta CLI no interactiva
- **Razon tecnica:** La verificacion compara el hash de cada archivo en el directorio de trabajo con el hash registrado en el commit actual. Si hay diferencias o archivos faltantes, se rechaza el cambio de rama con `ErrCambiosLocales`. Esto protege el trabajo del usuario de perdida accidental
- **Impacto:**
  - `VerificarCambiosLocales` en `restauracion/servicio_cambio_rama.go:149` implementa la verificacion
  - `CambiarARama` en `restauracion/servicio_cambio_rama.go:36` llama a la verificacion antes de proceder
  - Compara el arbol del commit actual con el estado real del sistema de archivos

---

## Fase 6: Resolucion de referencias

### Decision 13: Resolvedor de referencias centralizado

- **Fecha:** Fase de diseno de referencias
- **Problema:** Como coordinar la resolucion de HEAD y ramas desde multiples comandos
- **Decision tomada:** Servicio `ResolvedorReferencias` que orquesta `GestorHEAD` y `GestorRamas`
- **Alternativas evaluadas:**
  - Cada comando resuelve referencias manualmente: Duplicacion de codigo, propenso a inconsistencias
  - Un solo gestor que maneje HEAD y ramas: Rompe el principio de responsabilidad unica
  - Funciones sueltas sin estado: Dificil de testear y mantener
- **Razon tecnica:** El resolvedor centraliza la logica de seguir indirecciones (HEAD -> rama -> commit) y expone metodos claros como `ResolverCommitActual()` y `ObtenerRamaActual()`. Los comandos no necesitan conocer los detalles de como se almacenan HEAD y las ramas
- **Impacto:**
  - `ResolvedorReferencias` en `referencias/resolvedor_referencias.go:9` define la interfaz
  - Usado por `historial`, `estado`, `rama`, `cambiar-rama`

---

## Fase 7: Estado del repositorio

### Decision 14: Calculo de estado por comparacion de tres fuentes

- **Fecha:** Fase de diseno de estado
- **Problema:** Como determinar el estado de cada archivo (preparado, no preparado, sin cambios, eliminado)
- **Decision tomada:** Comparacion a tres vias: directorio de trabajo, indice y commit actual
- **Alternativas evaluadas:**
  - Comparacion solo trabajo vs indice: No detecta archivos nuevos relativos al commit
  - Timestamps de modificacion: No confiables, no detectan cambios revertidos
  - Hashes incrementales: Complejidad innecesaria para repositorios pequenos
- **Razon tecnica:** La comparacion a tres vias es el mismo enfoque de Git. Para cada archivo en el directorio de trabajo, se calcula su hash como blob y se compara con:
  1. El hash en el indice (si existe)
  2. El hash en el commit actual (si existe)
  
  Con estas tres fuentes se determinan 7 estados posibles
- **Impacto:**
  - `Calcular` en `estado/calculador_estado.go:40` implementa la comparacion
  - `aplanarArbol` en `estado/calculador_estado.go:143` convierte el arbol del commit en un mapa plano ruta->hash
  - `leerDirectorioTrabajo` en `estado/calculador_estado.go:174` recorre el sistema de archivos
  - Estados definidos en `estado/estado_archivo.go:5`: `NuevoNoPreparado`, `NuevoPreparado`, `ModificadoNoPreparado`, `ModificadoPreparado`, `EliminadoNoPreparado`, `EliminadoPreparado`, `SinCambios`

---

## Fase 8: Restauracion de directorio de trabajo

### Decision 15: Plan de restauracion con pasos ordenados

- **Fecha:** Fase de diseno de restauracion
- **Problema:** Como restaurar el directorio de trabajo al estado de un commit arbitrario
- **Decision tomada:** Generar un plan de restauracion con pasos de creacion y eliminacion de archivos/directorios
- **Alternativas evaluadas:**
  - Borrar todo y recrear: Ineficiente, pierde archivos no rastreados que el usuario podria querer conservar
  - Sincronizacion archivo por archivo sin plan: Dificil de validar y depurar
  - Usar diff de arboles: Requiere implementar comparacion de arboles, mas complejo
- **Razon tecnica:** El plan de restauracion es una lista ordenada de pasos que se ejecutan secuencialmente. Al cambiar de rama, primero se eliminan los archivos/directorios que no existen en el destino y luego se crean los del destino. Esto permite inspeccionar y validar el plan antes de ejecutarlo. Cada paso tiene una accion (`CrearArchivo`, `EliminarArchivo`, `CrearDirectorio`, `EliminarDirectorio`), una ruta y opcionalmente contenido
- **Impacto:**
  - `PlanRestauracion` en `restauracion/plan_restauracion.go:18` define la estructura del plan
  - `CrearPlanRestauracion` en `restauracion/restaurador_arbol.go:50` genera el plan desde un arbol
  - `AplicarPlan` en `restauracion/restaurador_arbol.go:98` ejecuta los pasos
  - Tipos de accion: `CrearArchivo`, `EliminarArchivo`, `CrearDirectorio`, `EliminarDirectorio`

---

## Fase 9: Historial de commits

### Decision 16: Historial lineal por recorrido de padres

- **Fecha:** Fase de diseno de historial
- **Problema:** Como recorrer y mostrar el historial de commits
- **Decision tomada:** Recorrido secuencial siguiendo el campo `padre` de cada commit, con deteccion de ciclos
- **Alternativas evaluadas:**
  - Almacenar historial en archivo separado: Duplicacion de datos, inconsistencia potencial
  - Ordenamiento topologico del DAG: Complejidad innecesaria sin soporte de merge (historial siempre lineal)
- **Razon tecnica:** Al no haber merge, el historial es estrictamente lineal. Se recorre desde HEAD hacia atras siguiendo el campo `padre`. Un mapa `visitados` detecta ciclos (que no deberian ocurrir pero se manejan como defensa). La cabecera del commit se parsea para extraer autor, fecha y mensaje
- **Impacto:**
  - `ObtenerHistorialDesde` en `historial/consultor_historial.go:47` recorre la cadena de commits
  - `ErrCicloDetectado` en `historial/consultor_historial.go:12` protege contra ciclos
  - Los commits se muestran del mas reciente al mas antiguo

---

## Fase 10: Localizacion del repositorio

### Decision 17: Busqueda ascendente del directorio `.minigit/`

- **Fecha:** Fase de diseno de repositorio
- **Problema:** Como encontrar el repositorio desde cualquier subdirectorio del proyecto
- **Decision tomada:** Recorrer hacia arriba el arbol de directorios hasta encontrar `.minigit/`
- **Alternativas evaluadas:**
  - Variable de entorno: Fragil, requiere configuracion adicional
  - Ruta absoluta en archivo de configuracion: No portable entre maquinas
  - Solo buscar en el directorio actual: Limita la usabilidad (no se podrian ejecutar comandos desde subdirectorios)
- **Razon tecnica:** El recorrido ascendente es el mismo comportamiento de Git: buscar `.minigit` en el directorio actual, luego en el padre, y asi hasta la raiz del sistema de archivos. Si no se encuentra, se emite `ErrNoEsRepositorio`
- **Impacto:**
  - `encontrarRepositorio` en `almacenamiento/almacen_objetos.go:24` implementa el recorrido
  - `LocalizarRepositorio` en `repositorio/localizador.go:11` devuelve la estructura con las rutas
  - `EsRepositorio` en `repositorio/localizador.go:35` verifica existencia sin construir estructura

---

## Fase 11: Constructor de arboles desde indice

### Decision 18: Construccion recursiva de arboles con agrupacion por prefijo de ruta

- **Fecha:** Fase de diseno de arboles
- **Problema:** Como construir la jerarquia de arboles a partir de una lista plana de entradas del indice
- **Decision tomada:** Agrupar entradas del indice por el primer componente de la ruta y construir recursivamente
- **Alternativas evaluadas:**
  - Construir arbol desde el sistema de archivos cada vez: Inconsistente con el indice (staging)
  - Representar el arbol como mapa anidado en memoria: Mas complejo de serializar
  - Aplanar todo en un solo arbol: No escala para proyectos con subdirectorios
- **Razon tecnica:** El constructor toma la lista plana de entradas del indice (`HASH RUTA`) y las agrupa por el primer segmento de la ruta. Los archivos en el nivel raiz se convierten en entradas blob. Los subdirectorios se procesan recursivamente, creando subarboles. Las entradas resultantes se ordenan alfabeticamente
- **Impacto:**
  - `construirArbol` en `arboles/constructor_arbol.go:53` implementa la agrupacion recursiva
  - `ConstruirDesdeIndice` en `arboles/constructor_arbol.go:45` es el punto de entrada
  - `ConstruirDesdeDirectorio` en `arboles/constructor_arbol.go:23` construye desde el sistema de archivos

---

## Fase 12: Configuracion del repositorio

### Decision 19: Archivo de configuracion minima en formato INI

- **Fecha:** Fase de diseno de repositorio
- **Problema:** Que configuracion minima necesita el repositorio
- **Decision tomada:** Archivo `.minigit/config` con formato INI basico: version del formato y algoritmo de hash
- **Alternativas evaluadas:**
  - Sin archivo de configuracion: Imposible detectar versiones futuras del formato
  - JSON/YAML: Mas complejos de parsear para solo dos campos
  - Variables de entorno: No persisten entre sesiones
- **Razon tecnica:** El formato INI es simple y suficiente para las necesidades actuales. La seccion `[nucleo]` contiene la version del formato del repositorio (`version = 1`) y el algoritmo de hash (`formatoObjetos = sha256`). Estos metadatos permitiran migraciones de formato en el futuro
- **Impacto:**
  - `InicializarRepositorio` en `repositorio/inicializador.go:48` escribe la configuracion inicial
  - La configuracion se crea en `init` y actualmente no se modifica durante la operacion

---

## Fase 13: Autor de commits

### Decision 20: Variables de entorno para nombre y email del autor

- **Fecha:** Fase de diseno de commits
- **Problema:** Como identificar al autor de cada commit
- **Decision tomada:** Leer `MINIGIT_AUTHOR_NAME` y `MINIGIT_AUTHOR_EMAIL` de variables de entorno; usar el nombre de usuario del sistema como fallback
- **Alternativas evaluadas:**
  - Archivo de configuracion global (`~/.minigitconfig`): Requiere crear y mantener otro archivo
  - Parametro en linea de comandos: Incomodo para uso frecuente
  - Usar siempre el usuario del sistema: Puede no ser el nombre deseado para commits publicos
- **Razon tecnica:** Las variables de entorno son faciles de configurar, no requieren archivos adicionales, y son el enfoque usado en sistemas CI/CD. El fallback a `user.Current().Username` garantiza que siempre haya un valor. El email por defecto es `usuario@minigit.local`
- **Impacto:**
  - `obtenerAutor` en `objeto/commit.go:46` implementa la resolucion
  - `MINIGIT_AUTHOR_NAME` y `MINIGIT_AUTHOR_EMAIL` son las variables de entorno leidas

---

## Fase 14: Entrada y salida de comandos

### Decision 21: Arquitectura de comandos con inyeccion de dependencias

- **Fecha:** Fase de diseno de consola
- **Problema:** Como organizar los comandos y sus dependencias
- **Decision tomada:** Cada comando es una estructura que recibe sus dependencias por constructor; la aplicacion orquesta la creacion de dependencias y el enrutamiento
- **Alternativas evaluadas:**
  - Funciones sueltas con dependencias globales: Dificil de testear, acoplamiento fuerte
  - Interfaz `Comando` con metodo `Ejecutar`: Requiere consistentemente firmas diferentes para cada comando
  - Patron command con contexto compartido: Menos explicito sobre dependencias
- **Razon tecnica:** La inyeccion de dependencias via constructor hace que las dependencias de cada comando sean explicitas y testeables. `NuevaAplicacion` en `consola/aplicacion.go:28` construye el grafo de dependencias completo (almacen -> serializadores -> comandos). El enrutamiento en `Ejecutar` de `consola/argumentos.go:9` despacha al comando correspondiente
- **Impacto:**
  - Cada comando en `interno/comandos/` sigue el mismo patron
  - `Aplicacion` en `consola/aplicacion.go:14` agrupa todos los comandos
  - La salida se escribe en `io.Writer` (inyectado), facilitando pruebas

---

## Fase 15: Manejo de errores

### Decision 22: Errores centinela con `errors.New`

- **Fecha:** Fase de diseno de dominio
- **Problema:** Como definir y propagar errores de dominio
- **Decision tomada:** Errores centinela exportados en el paquete `dominio` usando `errors.New`
- **Alternativas evaluadas:**
  - Errores con codigos numericos: Menos expresivos que errores con nombre
  - Tipos de error personalizados con campos adicionales: Complejidad innecesaria para comandos simples
  - fmt.Errorf en cada punto: Pierde la capacidad de comparar con `errors.Is`
- **Razon tecnica:** Los errores centinela permiten que el codigo cliente use `errors.Is(err, dominio.ErrCambiosLocales)` para tomar decisiones basadas en el tipo de error. Estan agrupados en `dominio/errores.go:5` para mantener un catalogo central de errores del dominio
- **Impacto:**
  - 12 errores definidos en `dominio/errores.go`
  - Errores semanticos: `ErrNoEsRepositorio`, `ErrCambiosLocales`, `ErrRamaNoEncontrada`, etc.
  - Los comandos envuelven errores con `fmt.Errorf("contexto: %w", err)` para preservar la cadena

---

## Fase 16: Compilacion y distribucion

### Decision 23: Dockerfile multi-etapa con Alpine

- **Fecha:** Fase de empaquetado
- **Problema:** Como distribuir MiniGit como contenedor
- **Decision tomada:** Dockerfile multi-etapa: compilar en `golang:1.22-alpine`, ejecutar en `alpine:3.19`
- **Alternativas evaluadas:**
  - Imagen unica con Go: Imagen mas pesada (~800MB vs ~15MB)
  - Distribucion solo como binario: Requiere que el usuario tenga Go instalado
  - Scratch como imagen final: No tiene certificados TLS ni herramientas basicas de depuracion
- **Razon tecnica:** La compilacion multi-etapa produce una imagen minima (~15MB) que solo contiene el binario compilado estaticamente. Alpine proporciona un entorno minimo con shell y herramientas basicas. El entrypoint es `minigit`, por lo que el contenedor se usa como `docker run minigit <comando>`
- **Impacto:**
  - `Dockerfile` en la raiz del proyecto define la construccion
  - Etapa 1: `golang:1.22-alpine` compila con `go build -o minigit ./cmd/minigit`
  - Etapa 2: `alpine:3.19` copia el binario a `/usr/local/bin/minigit`
  - `ENTRYPOINT ["minigit"]` permite pasar comandos directamente
