---
title: 'Reglas bajo demanda'
description: 'Organiza las instrucciones de tus agentes e indica cuándo deben consultar cada regla.'
---

Las reglas son archivos Markdown con instrucciones para tus agentes. Se guardan
en la carpeta de reglas que indica el manifiesto. Sus metadatos describen cuándo
debe consultarse cada archivo y en qué casos debe omitirse.

Chameleon genera un índice de reglas, o router, con esas condiciones. Este índice
permite decidir qué instrucciones consultar sin cargar de antemano el contenido
de todas las reglas.

## Crea y edita una regla

```sh
chameleon rules add anti-slop
chameleon rules add go --path=ddd
```

Con la configuración predeterminada, estos comandos crean `rules/anti-slop.md` y `rules/ddd/go.md`.
El argumento posicional indica el nombre de la regla, sin la extensión `.md`. `--path` indica los
subdirectorios, separados por puntos. Para cambiar la carpeta base, edita `locations.rules.folder`
en el [manifiesto](/es/reference/manifest/).

Este es un ejemplo de regla activa:

```md
---
type: Guidance
title: Escritura directa
description: Usa lenguaje concreto en textos para usuarios.
status: stable
x-chameleon-when:
  - Escribir o revisar textos para usuarios
x-chameleon-unless:
  - Conservar una cita literal
---

Usa verbos activos y nombra al responsable. Elimina las frases que no aporten información.
```

Los campos `x-chameleon-*` son extensiones de Chameleon. Consulta
[Markdown y OKF](/es/reference/markdown/) para conocer su relación con el formato estándar.

## Elige dónde guardar el índice de reglas

Por defecto, el índice se guarda en `ROUTER.md`. Incluye las rutas, las
descripciones y las condiciones para consultar u omitir cada regla. Una única
sección gestionada de `AGENTS.md` enlaza a este archivo. El índice no incorpora
el texto de las reglas, los prompts de agentes ni las skills.

Con `--omit-router-file`, el índice se incluye directamente en la sección
gestionada de `AGENTS.md`. Cambiar de modo actualiza esa sección sin duplicarla.
Si Chameleon encuentra un `ROUTER.md` que no gestiona o marcadores de sección
incorrectos, informa de un conflicto y conserva el contenido.

## Actualiza las reglas registradas

```sh
chameleon rules sync
chameleon rules sync --path=ddd
```

`rules sync` actualiza la lista del manifiesto a partir de los archivos válidos
que encuentra en la carpeta de reglas. Con `--path`, limita la operación al
subdirectorio indicado. No busca en el resto del repositorio ni convierte
metadatos arbitrarios. Tampoco incorpora un `anti-slop.md` situado en la raíz.

Las reglas en borrador o retiradas no se incluyen como instrucciones activas.
La validación comprueba las rutas y los metadatos. No puede comprobar que un
modelo de lenguaje haya seguido las instrucciones.

## Elimina una regla

```sh
chameleon rules delete go --path=ddd
```

Indica el nombre y los subdirectorios del mismo modo que al crear la regla.
El comando elimina el archivo registrado y su entrada en el manifiesto.
Conserva los archivos ajenos y los del destino del adaptador.

Utiliza `--dry-run` para revisar los cambios previstos antes de modificar archivos.
