# Formato de objetos en MiniGit

MiniGit almacena todos los objetos (blobs, arboles y commits) con un formato comun de cabecera seguido del contenido especifico del tipo. Cada objeto se comprime con zlib antes de guardarse en disco y se direcciona por el hash SHA-256 de los datos sin comprimir (cabecera + contenido).

## Cabecera comun

Todo objeto comienza con una cabecera en texto plano con el siguiente formato:

```
tipo tamano\0
```

Donde:
- `tipo`: uno de `blob`, `tree` o `commit`
- `tamano`: longitud en bytes del contenido (sin incluir la cabecera)
- `\0`: byte nulo como separador entre cabecera y contenido

Ejemplo: `blob 11\0` indica que los siguientes 11 bytes corresponden al contenido de un blob.

## Compresion

Despues de construir el objeto completo (cabecera + contenido), se comprime con zlib usando el nivel de compresion por defecto. El archivo resultante se almacena en `.minigit/objects/XX/XXXX...` donde `XX` son los dos primeros caracteres hexadecimales del hash y `XXXX...` los 62 restantes.

## Calculo del hash

El hash SHA-256 se calcula sobre los datos completos sin comprimir: `cabecera + contenido`. Esto garantiza la integridad del objeto: al leerlo, se descomprime, se recalcula el hash y se verifica que coincida con el nombre de archivo esperado.

```
hash = SHA-256("tipo tamano\0" + contenido)
```

## Blob

Un blob representa el contenido de un archivo. Su contenido es el texto o datos binarios del archivo tal cual, sin ninguna transformacion adicional. La codificacion de texto es UTF-8.

### Estructura

```
blob <tamano>\0<contenido del archivo>
```

### Ejemplo

Para un archivo `hola.txt` con contenido `Hola Mundo\n` (11 bytes):

**Cabecera:** `blob 11\0`

**Datos completos (hex):**
```
62 6c 6f 62 20 31 31 00 48 6f 6c 61 20 4d 75 6e 64 6f 0a
```
```
 b   l   o   b       1   1  \0   H   o   l   a       M   u   n   d   o  \n
```

**Hash SHA-256:** `7f83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069`

### Almacenamiento

Ruta en disco: `.minigit/objects/7f/83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069`

Contenido del archivo: datos comprimidos con zlib.

## Arbol (tree)

Un arbol representa un directorio. Contiene una lista de entradas, cada una apuntando a un blob (archivo) o a otro arbol (subdirectorio). Las entradas estan ordenadas alfabeticamente por nombre.

### Estructura de cada entrada

```
modo nombre\0<hash binario 32 bytes>
```

Donde:
- `modo`: `100644` para archivos (blob) o `40000` para directorios (subarbol)
- `nombre`: nombre del archivo o directorio, en texto UTF-8
- `\0`: byte nulo separador
- `<hash binario 32 bytes>`: hash SHA-256 en formato binario (32 bytes), no hexadecimal

Las entradas se concatenan una tras otra sin delimitadores adicionales.

### Orden de entradas

Las entradas se ordenan alfabeticamente por el campo `nombre`. Esto garantiza que arboles identicos produzcan hashes identicos independientemente del orden de insercion.

### Serializacion completa

```
tree <tamano>\0<entrada1><entrada2>...<entradaN>
```

### Ejemplo

Para un directorio que contiene:
- `README.md` (blob, hash `abc123...`)
- `src/` (subarbol, hash `def456...`)

Entrada 1 (README.md):
```
modo: 100644
nombre: README.md
hash: abc123... (32 bytes binarios)
```
Bytes: `31 30 30 36 34 34 20 52 45 41 44 4d 45 2e 6d 64 00 <32 bytes hash>`

Entrada 2 (src):
```
modo: 40000
nombre: src
hash: def456... (32 bytes binarios)
```
Bytes: `34 30 30 30 30 20 73 72 63 00 <32 bytes hash>`

**Tamano total del contenido:** 17 + 32 + 10 + 32 = 91 bytes (sin cabecera)

**Cabecera:** `tree 91\0`

**Hash:** SHA-256 de la cabecera + contenido serializado completo.

## Commit

Un commit representa una instantanea del repositorio en un momento dado. Apunta a un arbol raiz y opcionalmente a un commit padre. Incluye metadatos de autor y fecha.

### Estructura

```
arbol <hash>\n
[padre <hash>\n]
autor <nombre> <<email>> <fecha>\n
\n
<mensaje>
```

Campos:
- `arbol`: hash SHA-256 hexadecimal del arbol raiz (64 caracteres)
- `padre`: (opcional) hash SHA-256 hexadecimal del commit padre. Ausente en el commit inicial
- `autor`: nombre y correo en formato `Nombre <email>`, seguido de la fecha
- `fecha`: formato `2006-01-02 15:04:05 -0700`
- Linea en blanco (`\n`) como separador entre metadatos y mensaje
- `mensaje`: texto libre del mensaje de confirmacion, puede contener multiples lineas

### Codificacion

Todo el contenido del commit se codifica en UTF-8. El mensaje puede contener saltos de linea y cualquier caracter Unicode valido.

### Ejemplo: commit inicial (sin padre)

```
arbol a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2\n
autor Juan Perez <juan@ejemplo.com> 2026-07-25 10:30:00 -0500\n
\n
Commit inicial del proyecto
```

**Cabecera:** `commit 176\0`

**Hash:** SHA-256 de la cabecera + contenido serializado.

### Ejemplo: commit con padre

```
arbol b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2c3\n
padre a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8a9b0c1d2e3f4a5b6c7d8e9f0a1b2\n
autor Juan Perez <juan@ejemplo.com> 2026-07-25 11:00:00 -0500\n
\n
Agregar funcionalidad de busqueda
```

## Verificacion de integridad

Al leer un objeto del almacen:
1. Se descomprime el archivo con zlib
2. Se verifica que la cabecera contenga `tipo tamano\0` valido
3. Se verifica que el tamano declarado coincida con la longitud del contenido real
4. Se recalcula SHA-256 sobre los datos completos
5. Se compara con el hash esperado (derivado de la ruta del archivo)

Si alguna verificacion falla, se emite el error `ErrHashNoCoincide` o `ErrObjetoCorrupto`.

## Resumen de tipos

| Tipo   | Cabecera     | Contenido                                    |
|--------|-------------|----------------------------------------------|
| blob   | `blob N\0`  | Datos binarios del archivo                   |
| tree   | `tree N\0`  | Secuencia de entradas `modo nombre\0` + hash |
| commit | `commit N\0`| Campos de texto con metadatos y mensaje      |
