---
title: 'Instalación'
description: 'Instala Chameleon en Linux o macOS con Homebrew o el script de instalación de una versión concreta.'
---

Chameleon funciona en Linux y macOS, en equipos x86-64 y ARM64. Se distribuye
como un único ejecutable. Puedes instalarlo con Homebrew o con el script de instalación.

## Instala con Homebrew

```sh
brew install soulcodex/tap/chameleon
```

Para actualizarlo, utiliza también Homebrew:

```sh
brew upgrade chameleon
```

## Utiliza el script de instalación

Descarga el script desde la etiqueta de una versión concreta del repositorio.
Así, la URL apunta siempre al mismo código del instalador, sin seguir los cambios
de una rama:

```sh
curl --fail --show-error --location \
  https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/install.sh \
  --output install.sh
```

Revisa el script descargado antes de ejecutarlo:

```sh
bash install.sh
```

El script admite Linux y macOS. Instala el ejecutable en un directorio de tu
usuario y verifica su suma de comprobación. Conserva tu harness y los ajustes de
las herramientas de agentes.

No sobrescribe binarios ajenos ni instalaciones que gestione un gestor de
paquetes. Si has instalado Chameleon con Homebrew, utiliza Homebrew para actualizarlo.

Consulta las opciones del script, incluida la selección de versiones:

```sh
bash install.sh --help
```

## Comprueba la instalación

```sh
chameleon --version
```

Puedes consultar los binarios y las notas de cada versión en
[GitHub Releases](https://github.com/soulcodex/chameleon/releases).

Continúa con [Tu primer harness](/es/getting-started/quickstart/).
