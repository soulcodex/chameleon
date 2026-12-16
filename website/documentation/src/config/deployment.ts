import { env } from 'node:process';
import { writeFile } from 'node:fs/promises';
import type { AstroIntegration } from 'astro';

const targets = {
  development: { origin: 'http://127.0.0.1:4351', indexable: false },
  local: { origin: 'http://127.0.0.1:4352', indexable: false },
  production: {
    origin: 'https://docs.chameleon.soulcodex.link',
    indexable: true,
  },
} as const;

type Target = keyof typeof targets;
const requestedTarget = env['WEBSITE_DEPLOYMENT_TARGET'] ?? 'local';
function isTarget(value: string): value is Target {
  return Object.hasOwn(targets, value);
}
if (!isTarget(requestedTarget)) {
  throw new Error(`Unknown WEBSITE_DEPLOYMENT_TARGET: ${requestedTarget}`);
}

export const deployment = targets[requestedTarget];

export function deploymentHeaders(): AstroIntegration {
  return {
    name: 'chameleon-deployment-headers',
    hooks: {
      'astro:build:done': async ({ dir }) => {
        const headers = [
          '/*',
          '  X-Content-Type-Options: nosniff',
          '  Referrer-Policy: strict-origin-when-cross-origin',
          ...(!deployment.indexable
            ? ['  X-Robots-Tag: noindex, nofollow']
            : []),
          '',
        ];
        await writeFile(new URL('_headers', dir), headers.join('\n'));
      },
    },
  };
}
