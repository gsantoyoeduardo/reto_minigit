# Grafo de objetos en MiniGit

MiniGit organiza los datos del repositorio mediante un grafo aciclico dirigido (DAG) de objetos. Este modelo permite representar instantaneas completas del proyecto, su historial de cambios y las lineas de desarrollo paralelas mediante ramas.

## Modelo conceptual

El modelo se compone de tres tipos de objetos y dos tipos de referencias:

| Elemento      | Tipo      | Funcion                                                    |
|---------------|-----------|------------------------------------------------------------|
| Blob          | Objeto    | Representa el contenido de un archivo                      |
| Arbol (tree)  | Objeto    | Representa un directorio, apunta a blobs y subarboles      |
| Commit        | Objeto    | Representa una instantanea, apunta a un arbol y a un padre |
| Rama          | Referencia| Apunta a un commit, define una linea de desarrollo         |
| HEAD          | Referencia| Apunta a la rama actual (o commit en detached HEAD)        |

## Diagrama conceptual

```
HEAD ----+                              (referencia simbolica)
         |
         v
    +----------+                        (rama)
    |   main   |
    +----+-----+
         |
         v
    +----------+                        (commit)
    | commit B |----+
    +----+-----+    |
         |          |
    [padre]         [arbol]
         |          |
         v          v
    +----------+  +----------+          (arbol raiz)
    | commit A |  |  tree B  |
    +----+-----+  +----+-----+
         |             |
    [arbol]        [entradas]
         |             |
         v        +----+----+
    +----------+  |         |           (arbol)
    |  tree A  | blob   subtree
    +----+-----+  |         |
         |     README.md  src/
    [entradas]           +---+---+
         |               |       |       (blobs y subarboles)
    +----+----+       blob     blob
    |         |        |         |
   blob     blob    main.go  utils.go
    |         |
  README.md  main.go
```

## Como un blob representa contenido de archivo

Un blob contiene exclusivamente los datos del archivo. No almacena el nombre, ruta, permisos ni metadatos. Esto permite deduplicacion automatica: dos archivos con contenido identico producen el mismo hash y comparten el mismo blob en `.minigit/objects/`.

**Ejemplo:** Tres archivos con el mismo contenido "TODO\n" generan un unico blob compartido. El nombre y la ubicacion de cada archivo se definen en los arboles que los referencian.

```
README.md  -----\
TODO.txt   ------+----> blob (hash X)
docs/TODO  -----/
```

## Como un arbol apunta a blobs y subarboles

Un arbol es una lista ordenada de entradas. Cada entrada especifica:
- El modo (`100644` para blob, `40000` para tree)
- El nombre del archivo o directorio
- El hash SHA-256 del objeto referenciado (32 bytes binarios)

La jerarquia de directorios se modela anidando arboles: el arbol raiz del proyecto contiene entradas para cada archivo y subdirectorio en el nivel superior. Los subdirectorios son a su vez arboles con sus propias entradas.

**Ejemplo de arbol raiz para un proyecto con `README.md` y `src/main.go`:**

```
tree Raiz
  |-- entrada 1: modo=100644 nombre=README.md   hash=H1 (blob)
  |-- entrada 2: modo=40000  nombre=src         hash=H2 (tree)
        |
        tree src/
          |-- entrada 1: modo=100644 nombre=main.go  hash=H3 (blob)
```

## Como un commit apunta a un arbol raiz y a un commit padre

Un commit captura el estado completo del proyecto en un momento dado. Su campo `arbol` referencia el arbol raiz que describe la estructura de archivos en ese momento. Su campo `padre` (opcional) referencia el commit anterior, formando una cadena de historial.

Cada commit nuevo que se crea con `confirmar`:
1. Toma los archivos del indice
2. Construye un arbol que refleja esos archivos
3. Crea un commit con ese arbol y el commit actual como padre

Esto produce una cadena lineal de commits:

```
commit A  <---  commit B  <---  commit C
(arbol A)       (arbol B)       (arbol C)
```

**Ejemplo con dos commits:**

```
commit A (inicial):
  arbol: HASH_ARBOL_A
  padre: (ninguno)
  autor: Juan <juan@ejemplo.com> 2026-07-25 10:00:00 -0500
  mensaje: "Commit inicial"

commit B (segundo):
  arbol: HASH_ARBOL_B
  padre: HASH_COMMIT_A
  autor: Juan <juan@ejemplo.com> 2026-07-25 11:00:00 -0500
  mensaje: "Agregar documentacion"
```

## Como HEAD apunta a una rama que apunta a un commit

HEAD es una referencia simbolica que indica la rama activa. La rama a su vez es una referencia que apunta al commit mas reciente de esa linea de desarrollo.

```
HEAD --> ref: refs/heads/main --> main --> commit B --> commit A
```

Cuando se ejecuta `confirmar`:
1. Se crea un nuevo commit C apuntando al commit actual (commit B)
2. HEAD se resuelve para encontrar la rama activa (`main`)
3. La referencia de la rama `main` se actualiza para apuntar a commit C

```
HEAD --> ref: refs/heads/main --> main --> commit C --> commit B --> commit A
```

Cuando se ejecuta `cambiar-rama desarrollo`:
1. Se verifica que no haya cambios locales sin guardar
2. Se restaura el directorio de trabajo al arbol del commit apuntado por `desarrollo`
3. HEAD se actualiza a `ref: refs/heads/desarrollo`

```
HEAD --> ref: refs/heads/desarrollo --> desarrollo --> commit D --> commit B --> commit A
```

## Ejemplo completo: repositorio con 3 archivos en 2 commits

### Estructura inicial del proyecto

```
proyecto/
  README.md       contenido: "# Mi Proyecto\n"
  src/
    main.go       contenido: "package main\n"
    utils.go      contenido: "package main\n"
```

### Commit A (inicial)

**Paso 1: Agregar archivos**

```bash
minigit agregar README.md
minigit agregar src/main.go
minigit agregar src/utils.go
```

Esto crea tres blobs en `objects/`:

| Archivo       | Contenido          | Hash blob (SHA-256)         |
|---------------|--------------------|-----------------------------|
| README.md     | "# Mi Proyecto\n"  | H1 = SHA256("blob 14\0...") |
| src/main.go   | "package main\n"   | H2 = SHA256("blob 13\0...") |
| src/utils.go  | "package main\n"   | H2 = SHA256("blob 13\0...") |

Nota: `main.go` y `utils.go` tienen contenido identico, por lo que comparten el mismo blob H2.

**Paso 2: Crear commit**

```bash
minigit confirmar "Commit inicial"
```

Se construye la siguiente jerarquia de objetos:

```
commit A (HASH_COMMIT_A)
  arbol: HASH_ARBOL_RAIZ_A
  padre: (ninguno)
  mensaje: "Commit inicial"

arbol raiz A (HASH_ARBOL_RAIZ_A)
  entrada: 100644 README.md  -> H1 (blob)
  entrada: 40000  src        -> HASH_ARBOL_SRC_A (tree)

arbol src/ A (HASH_ARBOL_SRC_A)
  entrada: 100644 main.go   -> H2 (blob)
  entrada: 100644 utils.go  -> H2 (blob)
```

**Referencias:**

```
HEAD -> ref: refs/heads/main -> HASH_COMMIT_A
```

### Commit B (modificacion de README.md)

Se modifica `README.md` agregando una linea:

```
# Mi Proyecto\n\nDescripcion del proyecto\n
```

```bash
minigit agregar README.md
minigit confirmar "Agregar descripcion al README"
```

**Nuevos objetos creados:**

| Archivo       | Contenido nuevo                          | Hash blob (SHA-256)     |
|---------------|------------------------------------------|--------------------------|
| README.md     | "# Mi Proyecto\n\nDescripcion...\n"      | H3 (nuevo blob)          |

```
commit B (HASH_COMMIT_B)
  arbol: HASH_ARBOL_RAIZ_B
  padre: HASH_COMMIT_A
  mensaje: "Agregar descripcion al README"

arbol raiz B (HASH_ARBOL_RAIZ_B)
  entrada: 100644 README.md  -> H3 (blob nuevo)
  entrada: 40000  src        -> HASH_ARBOL_SRC_A (mismo tree, reutilizado)
```

**Referencias tras el commit:**

```
HEAD -> ref: refs/heads/main -> HASH_COMMIT_B -> HASH_COMMIT_A
```

### Grafo completo resultante

```
                    HEAD
                     |
                     v
                   main
                     |
                     v
                +----------+
                | commit B |
                +----+-----+
                     |
                [arbol]-------------------+
                [padre]                   |
                     |                    |
                     v                    v
                +----------+       +------------+
                | commit A |       | arbol B    |
                +----+-----+       +----+-------+
                     |                   |
                [arbol]           +-----+------+
                     |            |            |
                     v       README.md(H3)  src(HASH_ARBOL_SRC_A)
                +------------+                   |
                | arbol A    |              +----+----+
                +----+-------+              |         |
                     |                  main.go(H2) utils.go(H2)
                +----+------+
                |           |
           README.md(H1)  src(HASH_ARBOL_SRC_A)
                               |
                          +----+----+
                          |         |
                     main.go(H2) utils.go(H2)
```

### Observaciones sobre el ejemplo

1. **Deduplicacion de blobs:** `main.go` y `utils.go` comparten el blob H2 porque su contenido es identico. Solo ocupan espacio en disco una vez.

2. **Reutilizacion de arboles:** El subarbol `src/` no cambio entre el commit A y el commit B (ningun archivo dentro de `src/` fue modificado). Por lo tanto, el arbol `src/` (HASH_ARBOL_SRC_A) es referenciado por ambos arboles raiz A y B.

3. **Nuevo blob para README.md:** Al modificar el contenido de `README.md`, se crea un nuevo blob H3. El blob original H1 permanece en el almacen porque aun es referenciado por el arbol A (via commit A).

4. **Nuevo arbol raiz:** El arbol raiz B es un objeto nuevo porque una de sus entradas cambio (README.md apunta a H3 en lugar de H1). Los arboles son inmutables: cualquier cambio en una entrada produce un arbol completamente nuevo con un hash diferente.

5. **Historial inmutable:** El commit A nunca se modifica. El commit B lo referencia como padre, preservando la historia completa del proyecto. En cualquier momento se puede restaurar el estado del commit A leyendo su arbol y recreando los archivos.
