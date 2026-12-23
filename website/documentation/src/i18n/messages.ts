import type { Locale } from './locales';

const english = {
  start: 'Start',
  guides: 'Guides',
  adapters: 'Adapters',
  reference: 'Reference',
  documentation: 'Docs',
  siteTitle: 'Chameleon documentation',
  firstHarness: 'Create your first harness',
  mascot:
    'Chameleon mascot with a green bandana beside stacked building blocks',
  copy: 'Copy',
  copying: 'Copying…',
  copied: 'Copied',
  copyCommands: 'Copy commands',
  copyCode: 'Copy code',
  commandsCopied: 'Commands copied to clipboard.',
  codeCopied: 'Code copied to clipboard.',
  copyFailed: 'Could not copy. Select the text and copy it manually.',
  terminal: 'Terminal',
  plainText: 'Plain text',
};

type DocumentationCopy = typeof english;

export const messages = {
  en: english,
  es: {
    start: 'Primeros pasos',
    guides: 'Guías',
    adapters: 'Adaptadores',
    reference: 'Referencia',
    documentation: 'Documentación',
    siteTitle: 'Documentación de Chameleon',
    firstHarness: 'Crea tu primer harness',
    mascot:
      'Mascota de Chameleon con un pañuelo verde junto a una torre de bloques',
    copy: 'Copiar',
    copying: 'Copiando…',
    copied: 'Copiado',
    copyCommands: 'Copiar comandos',
    copyCode: 'Copiar código',
    commandsCopied: 'Comandos copiados al portapapeles.',
    codeCopied: 'Código copiado al portapapeles.',
    copyFailed: 'No se pudo copiar. Selecciona el texto y cópialo manualmente.',
    terminal: 'Terminal',
    plainText: 'Texto sin formato',
  },
} satisfies Record<Locale, DocumentationCopy>;
