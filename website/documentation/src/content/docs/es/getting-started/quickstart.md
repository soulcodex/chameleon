---
title: 'Tu primer harness'
description: 'Crea un repositorio para tu harness, añade una regla y revisa la configuración generada por un adaptador.'
---

Tu harness reúne las reglas, los prompts de agentes, las definiciones MCP y las
skills que quieres utilizar. Guárdalo en un repositorio separado de los proyectos
en los que trabajas para poder mantenerlo y reutilizarlo con Chameleon.

[Instala Chameleon](/es/getting-started/installation/) antes de empezar.

## Crea el harness

Inicializa el directorio en el que guardarás tu configuración:

```sh
chameleon init ./my-harness
cd ./my-harness
```

El archivo `chameleon.yaml` es el manifiesto del harness. Indica dónde se guardan
los recursos y cuáles se incluyen. Si ya existe un `AGENTS.md`, Chameleon conserva
todo su contenido salvo la sección que gestiona. Si no existe, crea uno mínimo
sin añadir un prompt de sistema.

Por defecto, el índice de reglas se guarda en `ROUTER.md`. Para incluirlo en la
sección gestionada de `AGENTS.md`, utiliza `--omit-router-file`.

## Añade una regla

```sh
chameleon rules add anti-slop
```

Este comando crea `rules/anti-slop.md` y registra `anti-slop.md` en el manifiesto.
Edita el archivo para añadir las instrucciones, una descripción y las condiciones
en las que se debe consultar. Crear un borrador no activa la regla. Consulta
[Reglas bajo demanda](/es/custom-rules/).

Para guardar una regla en un subdirectorio, indica su nombre sin la extensión
`.md` como argumento y los directorios con `--path`, separados por puntos:

```sh
chameleon rules add go --path=ddd
```

En este caso, el archivo se crea en `rules/ddd/go.md`. La carpeta base de las
reglas se configura en el manifiesto.

## Valida los archivos

```sh
chameleon check
```

La validación funciona sin conexión y no modifica archivos. Comprueba los
recursos del manifiesto e informa de los problemas que encuentra. No repara
archivos, descarga skills ni inicia herramientas o servidores MCP. El comando
`doctor` realiza la misma validación.

## Prepara la configuración de un adaptador

Cada adaptador convierte el harness al formato de una herramienta. Por ejemplo,
para generar la configuración de OpenCode con el perfil `default`:

```sh
chameleon sync --adapter opencode --profile default
```

El comando actualiza el índice de reglas y deja la configuración generada en la
zona de preparación. La herramienta aún no la utiliza. Revisa los archivos
antes de aplicarlos.

## Aplica la configuración

La opción `--apply` escribe en el destino del adaptador:

```sh
chameleon sync --adapter opencode --profile default --apply
```

Consulta las [capacidades de los adaptadores](/es/reference/adapters/) y la guía
del que hayas elegido antes de aplicar cambios. La guía de
[OpenCode](/es/guides/opencode/) detalla sus destinos, los conflictos posibles y
el efecto de habilitar servidores MCP.

## Continúa con tu harness

- Define [agentes](/es/agents/) con sus roles y prompts.
- Añade [servidores MCP](/es/guides/mcp/) con referencias a variables de entorno.
- Organiza tus [skills en ámbitos y perfiles](/es/skills/).
- Consulta el [manifiesto](/es/reference/manifest/) o los [comandos](/es/commands/).
