---
title: 'Manifiesto'
description: 'Configura las carpetas, los recursos y las opciones de tu harness en chameleon.yaml.'
---

`chameleon.yaml` es el manifiesto que editas para configurar el harness. Su campo
`api_version` utiliza el identificador `chameleon.soulcodex.link/v1alpha`.
La versión de este formato es independiente de la versión de la CLI, del esquema
del archivo de bloqueo y de OKF. El identificador no configura un dominio ni
indica un servicio remoto de validación.

## Estructura básica

El manifiesto agrupa las carpetas de recursos, los archivos incluidos y las
opciones de configuración. Los archivos YAML generados incluyen una referencia
a una versión concreta del esquema para el editor.

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json
api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: 300
router:
  mode: file
locations:
  rules:
    folder: rules
    entries: []
  agents:
    folder: agents
    entries: []
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: { path: shared }
    profiles:
      default: { scopes: [shared] }
    entries: []
  adapters:
    folder: adapters
    entries: []
  state:
    folder: .chameleon
mcp:
  servers: {}
```

Puedes dejar vacías las categorías que no utilices. `init` no registra archivos
que no existen ni inventa rutas de ajustes para los adaptadores. Los campos
propios de Chameleon usan `snake_case`. Los de cada adaptador o estándar
conservan sus nombres originales.

## Ubicaciones y rutas relativas

| Valor                                                                    | La ruta se interpreta desde     |
| ------------------------------------------------------------------------ | ------------------------------- |
| `locations.rules.entries[].path`                                         | La carpeta de reglas            |
| `locations.agents.entries[].path`                                        | La carpeta de agentes           |
| `locations.skills.scopes.<scope>.path`                                   | La carpeta de skills            |
| `source.path` declarado y destino de una skill local                     | La raíz del ámbito seleccionado |
| `locations.adapters.entries[].path`                                      | La carpeta de adaptadores       |
| Zona de preparación y registros del adaptador                            | La carpeta de estado            |
| `source.skill_path` de una skill remota                                  | El repositorio de origen        |
| Rutas con límites específicos de Markdown y enlaces del índice de reglas | La raíz del harness             |

Cada valor `folder` debe ser un único nombre de carpeta en minúsculas, válido en
los sistemas compatibles. Puede empezar por un punto. No puede estar vacío,
ser una ruta absoluta, incluir separadores de directorio ni coincidir con un
nombre de archivo de control reservado. Las carpetas de las distintas categorías
no pueden coincidir ni solaparse.

Cambiar una carpeta modifica cómo se interpretan las rutas. No mueve archivos ni
busca en la ubicación anterior. Tampoco transfiere los registros del adaptador.
El destino de cada adaptador se configura según su propia guía.

## Límites de Markdown

Si omites `markdown.max_lines`, el límite es de 300 líneas por archivo.
Puedes indicar otro entero positivo o utilizar `null` para desactivar el límite
tanto en los archivos fuente como en los generados. Las demás comprobaciones de
esquemas, rutas, metadatos, identificadores, archivos gestionados y exportación
siguen activas.

Para dar otro límite a un archivo, añade su ruta relativa a la raíz del harness
en `markdown.overrides`. Este fragmento permite 500 líneas en
`rules/anti-slop.md` y mantiene el límite predeterminado de 300:

```yaml
markdown:
  max_lines: 300
  overrides:
    rules/anti-slop.md: 500
```

Los límites específicos para rutas exactas deben ser enteros positivos. No se
aplican mientras el límite global esté desactivado y vuelven a aplicarse cuando
lo actives. No se aceptan cero, números negativos, booleanos ni cadenas de texto.
Consulta [Markdown y OKF](/es/reference/markdown/) para conocer cómo se cuentan las líneas.

## Validación en el editor y en la CLI

Los esquemas de Chameleon están integrados en el binario. Los archivos generados
incluyen URLs de GitHub que apuntan a una versión concreta de esos esquemas para
que el editor pueda descargarlos.

La CLI utiliza sus esquemas integrados sin descargarlos de la red. Una referencia
a otro esquema añadida por el usuario no cambia qué esquema utiliza la CLI.
La definición de un servidor MCP en un archivo independiente y el bloque MCP
del manifiesto tienen estructuras de entrada y esquemas distintos.
