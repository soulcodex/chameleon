import { deployment } from '@/config/deployment';

export function GET(): Response {
  const content = deployment.indexable
    ? `User-agent: *\nAllow: /\nSitemap: ${deployment.origin}/sitemap-index.xml\n`
    : 'User-agent: *\nDisallow: /\n';
  return new Response(content, {
    headers: { 'Content-Type': 'text/plain; charset=utf-8' },
  });
}
