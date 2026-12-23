---
title: 'Skills, ámbitos y perfiles'
description: 'Instala skills con todos sus recursos, organiza perfiles y conserva las versiones que has elegido.'
---

Una skill se instala como un paquete completo, con sus instrucciones y recursos.
Los ámbitos agrupan las skills en carpetas y los perfiles eligen qué grupos se
incluyen al generar la configuración de un adaptador.

El archivo de bloqueo registra las revisiones y la integridad del contenido.
Las descargas remotas utilizan HTTPS y solo se realizan cuando las solicitas.

## Agrupa las skills en ámbitos y combínalos en perfiles

Puedes elegir los nombres de los ámbitos. No tienes que limitarte a `work` y
`personal`. En este ejemplo, ambos perfiles incluyen las skills de `shared` y
añaden las de su propio contexto:

```yaml
locations:
  skills:
    folder: skills
    default_profile: personal
    scopes:
      shared: { path: shared }
      work: { path: work }
      personal: { path: personal }
    profiles:
      work: { scopes: [shared, work] }
      personal: { scopes: [shared, personal] }
    entries: []
```

La ruta de cada ámbito es relativa a la carpeta de skills. La combinación de
ámbito e ID identifica una skill en el manifiesto y en el archivo de bloqueo.
Un perfil no puede incluir dos skills con el mismo ID de salida. Si las hay,
Chameleon informa de un error en lugar de dar prioridad a una de ellas.

## Instala una skill remota o importa una local

```sh
chameleon skill install <source> --skill <path> --scope <scope>
chameleon skill import --path=<directory> --scope <scope>
```

Sustituye los valores entre `<` y `>` por los de tu caso. En `<source>` puedes
indicar `owner/repo` o una URL Git HTTPS. `--skill` selecciona una ruta dentro del
repositorio de origen. Si omites `--ref`, la declaración sigue la rama
predeterminada del repositorio. La instalación conserva todos los recursos del
paquete y la información sobre su procedencia.

El destino predeterminado es `<scope-root>/<id>`. El nombre del directorio
seleccionado puede usarse como ID si es válido. Con una única skill seleccionada,
`--id` permite elegir un ID explícito sin renombrar el directorio de origen.

La importación local copia el directorio que indiques y conserva el original.
No incorpora archivos ajenos del destino del adaptador ni busca skills en
los directorios vecinos.

Para acceder a una fuente privada, indica en `token_env` el nombre de la
variable de entorno que contiene el token. No incluyas credenciales en la URL.
Chameleon no utiliza SSH, archivos `.env`, gestores de credenciales ni sesiones
OAuth guardadas para descargar skills. Tampoco ejecuta los scripts descargados
ni los hooks de Git.

## Conserva las versiones en un único archivo de bloqueo

`chameleon.yaml` indica qué skills quieres incluir.
`chameleon.skills.lock.json`, en la raíz del harness, registra las revisiones,
los destinos, los resúmenes criptográficos del contenido y de las entradas del
manifiesto, y su procedencia sin credenciales. Inclúyelo en el control de versiones.
No lo edites a mano ni crees un archivo distinto para cada ámbito.

Para restaurar el contenido registrado:

```sh
chameleon skill install --locked
```

La restauración exige la revisión y el contenido exactos del archivo de bloqueo.
Si no están disponibles, falla en lugar de descargar la última revisión de la
rama. El resumen criptográfico permite comprobar la integridad. No garantiza
que las instrucciones o los scripts de una skill sean seguros.

## Organiza sin conexión y solicita las actualizaciones

`skill list` y `skill inspect` muestran las skills instaladas sin usar la red.
Habilitar o deshabilitar una skill cambia si se incluye en la configuración,
pero conserva sus archivos y su entrada en el archivo de bloqueo.
`skill sync` y `sync` también funcionan sin conexión y conservan las versiones registradas.

```sh
chameleon skill sync --profile personal
chameleon skill check-updates
chameleon skill update --scope work
```

Consultar o descargar actualizaciones sí utiliza la red. Una skill fijada a un
commit o una etiqueta exacta conserva esa referencia hasta que la cambies.
Si has editado sus archivos, Chameleon impide sustituirlos durante la actualización.

`skill lock` permite actualizar las entradas locales después de comprobarlas.
No sirve para inventar la procedencia de una descarga ni para dar por originales
archivos remotos que se han modificado.

## Elimina una skill o aplícala mediante un adaptador

Al eliminar una skill, se borran sus entradas del manifiesto y del archivo de
bloqueo. Su contenido descargado solo se borra si lo gestiona Chameleon y no se
ha modificado. Se conservan los originales de las skills locales o importadas
y los archivos ajenos.

Si se produce un error de entrada o salida durante la escritura, la operación se
detiene e informa de los cambios completados y pendientes. No los deshace automáticamente.

Instalar o actualizar una skill no la activa en una herramienta. Para ello,
revisa la configuración generada y aplícala mediante el
[adaptador correspondiente](/es/reference/adapters/).
