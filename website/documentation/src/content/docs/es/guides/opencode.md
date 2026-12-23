---
title: 'Adaptador de OpenCode'
description: 'Genera, revisa y aplica la configuración de OpenCode a partir de tu harness.'
sidebar:
  label: OpenCode
---

El adaptador de OpenCode convierte tu harness al formato de configuración de
OpenCode. Primero genera los archivos en una zona de preparación. Después puedes
revisarlos y decidir cuándo aplicarlos.

## Prepara la configuración

```sh
chameleon sync --adapter opencode --profile default
```

`sync` actualiza el índice de reglas y prepara las skills del perfil seleccionado
con las versiones del archivo de bloqueo. No modifica la configuración que
utiliza OpenCode. Los archivos preparados están separados de los activos para
que una edición o actualización del harness no se aplique por su cuenta.

## Aplica los cambios

```sh
chameleon sync --adapter opencode --profile default --apply
```

Por defecto, el destino es el directorio de configuración del usuario definido
por OpenCode según XDG. Utiliza `--config-dir <path>` para elegir otro.
Chameleon no busca configuraciones en proyectos ni consulta las políticas del
sistema o de gestión de dispositivos (MDM).

**OpenCode puede iniciar los servidores MCP habilitados o conectarse a ellos
cuando utilice la configuración aplicada.** La validación sin conexión no
inicia esos procesos ni establece conexiones.

## Qué archivos y ajustes gestiona el adaptador

| Elemento                  | Configuración en OpenCode                                                                                 |
| ------------------------- | --------------------------------------------------------------------------------------------------------- |
| Instrucciones             | `<config-dir>/chameleon/harness/AGENTS.md` y los archivos de reglas e índice incluidos en el manifiesto   |
| Registro de instrucciones | Una entrada con la ruta absoluta de la copia de `AGENTS.md`                                               |
| Agentes                   | Archivos `agents/<id>.md` generados a partir de los roles del harness                                     |
| Skills                    | Paquetes completos en `skills/<id>/`, habilitados en el perfil y con las versiones del archivo de bloqueo |
| Servidores MCP            | Entradas completas que gestiona Chameleon en `mcp.servers`                                                |

El adaptador convierte el ID, la descripción y el prompt de cada agente al
formato de OpenCode. Los modelos, modos y permisos se configuran por separado
en los ajustes del adaptador. Los datos de procedencia sin un campo equivalente
se conservan en los archivos originales. Los conceptos que no se pueden
representar se notifican mediante un diagnóstico.

Los archivos del harness no necesitan rutas absolutas específicas de tu equipo.
Se conservan el `AGENTS.md` existente de OpenCode y los demás ajustes de
proveedores, plugins, modelos y permisos, incluidos los valores JSONC desconocidos
y sus comentarios. Los ajustes de la herramienta siguen
separados de los prompts del harness.

## Autenticación y variables de entorno de MCP

El adaptador convierte `stdio` en un MCP local de OpenCode, con el comando y sus
argumentos en una lista. `streamable-http` se convierte en un MCP remoto, con
su URL y la configuración de autenticación correspondiente.

Las referencias a variables de entorno se expresan con el formato de OpenCode.
Por ejemplo, una cabecera con `env: EXAMPLE_TOKEN` y el prefijo `"Bearer "` se
convierte en `Bearer {env:EXAMPLE_TOKEN}`. El valor del token no se guarda en
los archivos del harness ni en los informes o registros de Chameleon.

Si omites la autenticación o eliges OAuth, se mantienen los valores predeterminados
de OAuth de OpenCode. La autenticación por cabeceras utiliza las referencias
indicadas y desactiva OAuth con `oauth: false`. Elegir `none` también desactiva
OAuth, pero no añade cabeceras de autenticación. El adaptador no desactiva OAuth
para todos los servidores de forma indiscriminada.

## Resuelve los conflictos antes de volver a aplicar

Chameleon detiene la aplicación si una ruta o clave que necesita escribir entra
en conflicto con contenido ajeno, si ha cambiado contenido que gestiona o si
encuentra claves JSONC en conflicto. Si existen a la vez `opencode.json` y
`opencode.jsonc`, informa de la ambigüedad. No hay
una opción general para forzar la sobrescritura o adoptar archivos ajenos.

La carpeta de estado guarda registros de los archivos y las claves que gestiona
el adaptador, junto con sus resúmenes criptográficos anteriores. Cambiar esa
carpeta no traslada los registros ni autoriza a modificar otros archivos.
La ausencia de un registro tampoco permite sobrescribir o borrar contenido desconocido.

Si una escritura falla a mitad de la operación, revisa las acciones completadas,
fallidas y pendientes, y comprueba los archivos antes de reintentar.
Chameleon no supervisa OpenCode, no detiene los procesos MCP ya iniciados ni
revierte el estado de las sesiones OAuth.
Tampoco garantiza qué ajuste prevalece entre todas sus capas de configuración.

Consulta [Resolución de problemas](/es/troubleshooting/) si la operación no puede continuar.
