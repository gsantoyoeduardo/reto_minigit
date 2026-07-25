# MiniGit - Sistema de Control de Versiones en Go

MiniGit es un sistema de control de versiones distribuido implementado en Go. Proporciona las operaciones fundamentales de control de versiones: seguimiento de cambios, confirmaciones, ramas y navegacion del historial. Utiliza SHA-256 para el direccionamiento de contenido y almacena objetos en formato comprimido con zlib.

## Requisitos

- Go 1.22 o superior

## Compilacion

```bash
go build ./...
```

Para compilar el binario:

```bash
go build -o minigit ./cmd/minigit
```

## Ejecucion

```bash
./minigit <comando>
```

## Lista de comandos

Todos los comandos aceptan nombres en español o inglés:

| Español | Inglés | Descripción |
|---------|--------|-------------|
| `init` | `init` | Inicializa un repositorio vacío |
| `hash-objeto` | `hash-object` | Calcula y almacena hash de un archivo |
| `cat-archivo` | `cat-file` | Muestra tipo o contenido de un objeto |
| `escribir-arbol` | `write-tree` | Crea un árbol desde el directorio actual |
| `listar-arbol` | `ls-tree` | Lista entradas de un árbol |
| `agregar` | `add` | Agrega archivos al área de preparación |
| `confirmar` | `commit` | Crea una confirmación con los cambios |
| `historial` | `log` | Muestra el historial de confirmaciones |
| `estado` | `status` | Muestra el estado del repositorio |
| `rama` | `branch` | Lista o crea ramas |
| `cambiar-rama` | `checkout` | Cambia a otra rama |

### init

Crea un repositorio MiniGit vacio en el directorio actual. Inicializa la estructura `.minigit/` con `objects/`, `refs/heads/`, `HEAD`, `index` y `config`. La rama por defecto es `main`.

```bash
./minigit init
```

Salida:
```
Repositorio minigit inicializado en /ruta/al/proyecto/.minigit
```

### hash-objeto / hash-object

Calcula el hash SHA-256 de un archivo y lo almacena como objeto blob en `.minigit/objects/`. Muestra el hash hexadecimal de 64 caracteres.

```bash
./minigit hash-objeto README.md
```

Salida:
```
<64 caracteres hexadecimales del hash SHA-256>
```

### cat-archivo / cat-file

Muestra el tipo (-t) o contenido (-p) de un objeto almacenado por su hash.

```bash
./minigit cat-archivo -t <hash>
./minigit cat-archivo -p <hash>
```

Salida con -t:
```
tipo: blob
```

Salida con -p (para un blob):
```
(contenido del archivo)
```

### escribir-arbol / write-tree

Crea un objeto arbol a partir del directorio de trabajo actual y lo almacena. Recorre recursivamente el directorio, excluyendo `.minigit/`.

```bash
./minigit escribir-arbol
```

Salida:
```
a1b2c3d4e5f6...
```

### listar-arbol / ls-tree

Muestra las entradas de un objeto arbol. Con la opcion -r muestra el arbol de forma recursiva.

```bash
./minigit listar-arbol a1b2c3d4e5f6...
./minigit listar-arbol -r a1b2c3d4e5f6...
```

Salida:
```
100644 blob abc123...    README.md
40000 tree def456...     src
```

### agregar / add

Agrega archivos o directorios al area de preparacion (staging). Los archivos se almacenan como blobs y se registran en el indice. Soporta multiples archivos y directorios recursivos.

```bash
./minigit agregar README.md docs/
./minigit add src/main.go
```

Salida:
```
Agregado: README.md (<hash_corto>)
```

### confirmar / commit

Crea una confirmacion (commit) con los archivos que estan en el area de preparacion. Requiere un mensaje descriptivo.

```bash
./minigit confirmar "Primer commit del proyecto"
```

Salida:
```
[a1b2c3d] Primer commit del proyecto
```

### historial / log

Muestra el historial de confirmaciones de la rama actual, desde la mas reciente hasta la inicial.

```bash
./minigit historial
```

Salida:
```
commit a1b2c3d4...
autor: usuario <usuario@minigit.local>
fecha: 2026-07-25 10:30:00

Primer commit del proyecto
```

### estado / status

Muestra el estado del directorio de trabajo comparandolo con el indice y el ultimo commit.

```bash
./minigit estado
```

Salida:
```
Cambios preparados para commit:
  nuevo_preparado: src/main.go

Cambios no preparados:
  modificado_no_preparado: README.md
```

### rama / branch

Sin argumentos, lista todas las ramas locales marcando la rama actual con un asterisco. Con un nombre como argumento, crea una nueva rama apuntando al commit actual.

```bash
./minigit rama
./minigit rama feature-nueva
```

Salida (listar):
```
* main
  feature-nueva
```

Salida (crear):
```
Rama 'feature-nueva' creada en a1b2c3d
```

### cambiar-rama / checkout

Cambia a la rama especificada. Restaura el directorio de trabajo al estado del ultimo commit de la rama destino. Verifica que no haya cambios locales sin guardar antes de cambiar.

```bash
./minigit cambiar-rama feature-nueva
```

Salida:
```
Cambiado a rama 'feature-nueva'
```

## Estructura de .minigit

```
.minigit/
  HEAD              # Referencia simbolica a la rama actual
  config            # Configuracion del repositorio
  index             # Area de preparacion (staging)
  objects/          # Almacen de objetos (blobs, arboles, commits)
    XX/
      XXXX...       # Objeto almacenado (hash = XX + XXXX...)
  refs/
    heads/          # Referencias a commits por rama
      main
      feature-nueva
```

## Limitaciones

- No soporta fusion (merge) de ramas
- No soporta comparacion de diferencias (diff)
- No soporta etiquetas (tags)
- No soporta remotos (push, pull, clone)
- No soporta submodulos
- No soporta ganchos (hooks)
- No soporta cherry-pick, rebase ni stash
- Sin resolucion de conflictos
- Sin indices binarios (formato texto plano)
- Sin compresion delta entre objetos

## Decisiones principales

- **SHA-256**: Elegido sobre SHA-1 por mayor seguridad y recomendacion de estandares modernos
- **Formato simbolico HEAD**: `ref: refs/heads/rama` permite cambiar de rama sin modificar directamente la referencia al commit
- **Compresion zlib**: Nivel por defecto de zlib para equilibrio entre velocidad y espacio
- **Formato de cabecera**: `tipo tamano\0contenido`, inspirado en Git pero simplificado
- **Indice en texto plano**: Formato `HASH RUTA\n` para legibilidad y simplicidad
- **Escritura atomica**: Archivo temporal + rename para indice y referencias
- **Modos de arbol**: `100644` para archivos (blob), `40000` para directorios (tree)

## Como ejecutar pruebas

```bash
go test ./...
```

## Ejemplo de flujo completo

```bash
# 1. Inicializar repositorio
./minigit init

# 2. Crear archivos
echo "Hola Mundo" > README.md
mkdir src
echo 'package main' > src/main.go

# 3. Agregar archivos al staging (espanol o ingles)
./minigit agregar README.md src/
# o bien:
./minigit add README.md src/

# 4. Verificar estado
./minigit estado
# o bien:
./minigit status

# 5. Crear primer commit
./minigit confirmar "Commit inicial"
# o bien:
./minigit commit "Commit inicial"

# 6. Ver historial
./minigit historial
# o bien:
./minigit log

# 7. Crear nueva rama
./minigit rama desarrollo
# o bien:
./minigit branch desarrollo

# 8. Cambiar a la nueva rama
./minigit cambiar-rama desarrollo
# o bien:
./minigit checkout desarrollo

# 9. Hacer cambios en la nueva rama
echo "Nueva funcionalidad" >> README.md
./minigit add README.md
./minigit commit "Agregar descripcion de funcionalidad"

# 10. Verificar ramas
./minigit branch
```
