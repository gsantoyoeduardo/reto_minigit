# Estructura del repositorio MiniGit

Todo repositorio MiniGit reside dentro del directorio `.minigit/` en la raiz del proyecto. Esta carpeta contiene todos los datos necesarios para el control de versiones: objetos, referencias, indice de preparacion y configuracion.

## Vista general

```
proyecto/
  .minigit/
    HEAD
    config
    index
    objects/
      XX/
        XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
    refs/
      heads/
        main
        desarrollo
        feature-x
  README.md
  src/
    main.go
```

## Descripcion de archivos y directorios

### `.minigit/`

Directorio raiz del repositorio. Se crea con `minigit init`. Su presencia indica que el directorio actual (o un ancestro) es un repositorio MiniGit. La localizacion del repositorio se realiza recorriendo hacia arriba en el arbol de directorios hasta encontrar `.minigit/`.

### `.minigit/objects/`

Almacen de objetos direccionado por contenido. Cada objeto (blob, tree, commit) se identifica por su hash SHA-256 de 64 caracteres hexadecimales.

**Estructura de directorios:**

Los dos primeros caracteres del hash forman el nombre del subdirectorio. Los 62 caracteres restantes forman el nombre del archivo. Esta division en dos niveles evita que un solo directorio contenga demasiados archivos.

```
.minigit/objects/
  a1/
    b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2
  e3/
    b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
```

**Formato de cada archivo:** Datos comprimidos con zlib (nivel por defecto). Al descomprimir, se obtiene el objeto en formato `tipo tamano\0contenido`.

**Inmutabilidad:** Los objetos nunca se modifican. Si un archivo cambia, se crea un nuevo blob con un nuevo hash. Esta es la base del modelo de contenido direccionable.

### `.minigit/refs/heads/`

Directorio que contiene las referencias a commits por rama. Cada archivo en este directorio representa una rama y contiene unicamente el hash SHA-256 del commit al que apunta.

```
.minigit/refs/heads/
  main        -> contiene: a1b2c3d4...\n
  desarrollo  -> contiene: b2c3d4e5...\n
```

**Formato:** Texto plano, el hash hexadecimal de 64 caracteres seguido de un salto de linea.

**Operaciones:**
- Crear rama: escribir un nuevo archivo con el hash del commit actual
- Actualizar rama: sobrescribir el archivo con el hash del nuevo commit (tras `confirmar`)
- Cambiar de rama: modificar HEAD para apuntar a la referencia deseada
- Eliminar rama: borrar el archivo correspondiente

**Escritura atomica:** Las referencias se escriben usando la tecnica de archivo temporal + rename (`escrituraAtomica` en `referencias/gestor_head.go:73`):
1. Escribir contenido en `ruta.tmp`
2. Renombrar `ruta.tmp` a `ruta`

Esto previene corrupcion en caso de fallo durante la escritura.

### `.minigit/HEAD`

Referencia que indica cual es la rama actual (o commit, en modo detached HEAD). Es un archivo de texto plano.

**Formato simbolico (normal):**

```
ref: refs/heads/main\n
```

Cuando HEAD contiene una referencia simbolica, las operaciones de commit actualizan automaticamente la referencia de la rama correspondiente (via `gestorHEAD.Escribir()`).

**Formato directo (detached HEAD):**

```
a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2\n
```

Cuando HEAD apunta directamente a un hash, el repositorio esta en estado "detached HEAD". Los commits en este estado no avanzan ninguna rama.

**Inicializacion:** Al crear el repositorio, HEAD se inicializa como `ref: refs/heads/main\n` apuntando a la rama por defecto `main`.

### `.minigit/index`

Area de preparacion (staging area). Archivo de texto plano que registra los archivos que se incluiran en el proximo commit.

**Formato:**

```
HASH RUTA\n
```

Donde:
- `HASH`: hash SHA-256 hexadecimal de 64 caracteres del blob correspondiente
- `RUTA`: ruta relativa del archivo desde la raiz del repositorio

Cada linea representa una entrada. Las entradas se mantienen ordenadas alfabeticamente por ruta.

**Ejemplo:**

```
a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2 README.md
b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3 src/main.go
c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3d4 test/ejemplo_test.go
```

**Operacion `agregar`:**
1. Leer el archivo del disco
2. Calcular su hash SHA-256 como blob
3. Guardar el blob en `objects/`
4. Agregar o actualizar la entrada en el indice
5. Guardar el indice atomicamente (temp + rename)

**Escritura atomica:** Igual que las referencias, el indice se escribe con archivo temporal + rename (`indice.Guardar()` en `indice/almacen_indice.go:62`).

### `.minigit/config`

Archivo de configuracion del repositorio en formato INI basico.

**Contenido inicial:**

```ini
[nucleo]
	version = 1
	formatoObjetos = sha256
```

**Campos:**
- `version`: version del formato del repositorio
- `formatoObjetos`: algoritmo de hash utilizado (`sha256`)

La configuracion se crea al inicializar y no se modifica durante la operacion normal.

## Flujo de operaciones sobre la estructura

### init

1. Crear `.minigit/`
2. Crear `.minigit/objects/`
3. Crear `.minigit/refs/`
4. Crear `.minigit/refs/heads/`
5. Crear `.minigit/HEAD` con `ref: refs/heads/main\n`
6. Crear `.minigit/index` vacio
7. Crear `.minigit/config` con configuracion inicial

### agregar

1. Leer archivo del directorio de trabajo
2. Guardar blob en `.minigit/objects/`
3. Actualizar `.minigit/index`

### confirmar

1. Leer `.minigit/index`
2. Construir arbol a partir del indice
3. Guardar arbol en `.minigit/objects/`
4. Leer referencia actual via `.minigit/HEAD`
5. Crear commit con arbol y padre
6. Guardar commit en `.minigit/objects/`
7. Actualizar la referencia de la rama

### cambiar-rama

1. Resolver hash de la rama destino desde `.minigit/refs/heads/`
2. Verificar que no haya cambios locales sin guardar
3. Leer el arbol del commit destino
4. Crear plan de restauracion (crear/eliminar archivos y directorios)
5. Eliminar archivos no presentes en el destino
6. Crear archivos del destino
7. Actualizar `.minigit/HEAD` para apuntar a la nueva rama
