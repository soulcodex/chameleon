---
title: 'Comandos'
description: 'Consulta qué hace cada comando de Chameleon y qué archivos puede modificar.'
---

Utiliza `chameleon help` o la opción `--help` de cada comando para consultar sus
argumentos. Sustituye los valores entre `<` y `>` por los de tu caso.

Para trabajar con un harness existente, utiliza la opción global `--root <dir>`
con una carpeta que contenga `chameleon.yaml`. Si la omites, Chameleon busca el
manifiesto más cercano en el directorio actual y sus directorios superiores.
Si la carpeta indicada no es válida, informa de un error sin buscar otro harness.

`init` utiliza la ruta que indiques como argumento. Si no indicas una ruta,
utiliza `--root` o el directorio actual. No combines el argumento de ruta con
un `--root` explícito. Init no busca otro destino en los directorios superiores.

Todos los comandos que modifican contenido aceptan `--dry-run` para revisar los
cambios previstos. En una operación sin conexión, esta opción no crea archivos
de preparación, registros, archivos temporales ni bloqueos de escritura.

Una simulación de descarga remota sí puede utilizar la red y un directorio
temporal privado. No modifica los archivos del harness, los paquetes instalados,
el archivo de bloqueo ni la configuración del adaptador.

## Harness y configuración de adaptadores

| Comando                                                                          | Qué hace                                                                                                  |
| -------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `chameleon init [path] [--omit-router-file] [--format text\|json]`               | Crea el harness, conserva el contenido existente de `AGENTS.md` y elige dónde guardar el índice de reglas |
| `chameleon sync [--adapter <name>] [--profile <name>]`                           | Actualiza el índice de reglas y prepara la configuración del adaptador seleccionado                       |
| `chameleon sync --adapter <name> --profile <name> --apply [--config-dir <path>]` | Aplica la configuración en el destino del adaptador                                                       |
| `chameleon check [--format text\|json]`                                          | Valida el harness sin conexión y sin modificar archivos                                                   |
| `chameleon doctor [--format text\|json]`                                         | Realiza la misma validación que `check`                                                                   |
| `chameleon --version`, `chameleon help`                                          | Muestra la versión de Chameleon o la ayuda de la CLI, respectivamente                                     |

`sync` también acepta `--omit-router-file` y `--dry-run`. La opción `--apply`
modifica el destino del adaptador. Consulta
[Qué archivos gestiona Chameleon](/es/concepts/ownership/) y la guía del
[adaptador](/es/reference/adapters/) para conocer sus efectos.

## Reglas y agentes

| Comando                                                                    | Qué hace                                                                                            |
| -------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `chameleon rules add <name> [--path=<dotted-nesting>] [--format markdown]` | Crea un archivo en la carpeta de reglas y lo registra en el manifiesto                              |
| `chameleon rules delete <name> [--path=<dotted-nesting>]`                  | Elimina el archivo de la regla y su entrada en el manifiesto                                        |
| `chameleon rules sync [--path=<dotted-nesting>]`                           | Actualiza la lista del manifiesto con las reglas válidas de la carpeta o del subdirectorio indicado |
| `chameleon agent add <id>`                                                 | Crea un agente en borrador con un ID de rol único                                                   |
| `chameleon agent delete <id>`                                              | Elimina el archivo del agente y su entrada en el manifiesto                                         |
| `chameleon agent sync`                                                     | Actualiza la lista del manifiesto a partir de los archivos de agentes válidos                       |

Con la carpeta predeterminada, `rules add anti-slop` crea `rules/anti-slop.md` y
`rules add go --path=ddd` crea `rules/ddd/go.md`.

## Servidores MCP

| Comando                                           | Qué hace                                                                 |
| ------------------------------------------------- | ------------------------------------------------------------------------ |
| `chameleon mcp add <id> --file <definition.yaml>` | Importa la definición de un servidor, la valida y la añade deshabilitada |
| `chameleon mcp delete/list/enable/disable`        | Elimina, consulta, habilita o deshabilita las definiciones de servidores |

Las barras agrupan nombres de subcomandos, no una invocación completa.
Elige uno y consulta sus argumentos con `--help` antes de ejecutarlo.
Estas operaciones no inician servidores ni establecen conexiones.

## Skills

| Comando                                                                                     | Qué hace                                                                                             |
| ------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `chameleon skill install <source> --skill <path> --scope <scope> [--ref <ref>] [--id <id>]` | Descarga los paquetes seleccionados con todos sus recursos. `add` es un alias de `install`           |
| `chameleon skill install --locked [--scope <scope>]`                                        | Restaura las versiones y el contenido del archivo de bloqueo                                         |
| `chameleon skill import --path=<directory> --scope <scope>`                                 | Copia el directorio local indicado y conserva el original                                            |
| `chameleon skill list/inspect/enable/disable/move/remove`                                   | Consulta, habilita, deshabilita, mueve o elimina skills identificadas por ámbito e ID                |
| `chameleon skill check-updates`                                                             | Consulta las fuentes remotas para buscar actualizaciones                                             |
| `chameleon skill update [<scope/id>] [--scope <scope>\|--all]`                              | Actualiza las skills seleccionadas desde sus fuentes                                                 |
| `chameleon skill scope add/delete/list`                                                     | Crea, elimina o muestra los ámbitos                                                                  |
| `chameleon skill profile add/delete/list`                                                   | Crea, elimina o muestra los perfiles                                                                 |
| `chameleon skill sync [--profile <name>]`                                                   | Comprueba y prepara el perfil sin conexión                                                           |
| `chameleon skill lock`                                                                      | Actualiza las entradas locales verificadas sin cambiar las revisiones remotas fijadas                |
| `chameleon skill recover-metadata <scope/id> --source <repo> [--ref <ref>]`                 | Verifica que la fuente indicada corresponde al contenido antes de recuperar sus datos de procedencia |

Consulta con `--help` los argumentos de cada comando. `delete` es un alias de
`skill remove`. Cuando una fuente contiene varias skills, puedes seleccionarlas
con sus opciones, utilizar `--all` o elegirlas de forma interactiva en una terminal.

Todos los ámbitos comparten un único archivo de bloqueo. Consulta
[Skills, ámbitos y perfiles](/es/skills/).

## Si una operación falla durante la escritura

Antes de escribir, los comandos validan todos los cambios previstos. Si después
se produce un error de entrada o salida, Chameleon detiene las acciones restantes
e indica cuáles se han completado, cuál ha fallado y cuáles quedan pendientes.
No deshace los cambios automáticamente. `check` y `doctor` permiten comprobar
el estado, pero no reparan los archivos.
