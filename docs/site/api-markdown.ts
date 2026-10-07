import {createApiPageMD} from 'docusaurus-plugin-openapi-docs/lib/markdown';
import type {ApiPageMetadata} from 'docusaurus-plugin-openapi-docs/src/types';

/**
 * Escapes `<` and `>` outside code spans so that placeholders such as `<public host>` are not
 * parsed as JSX tags. The plugin's own escaping skips anything starting like an HTML tag
 * (`<p…`, `<b…`, `<a…`), which breaks the MDX build for summaries like "https://<public host>/…".
 */
export function escapePlaceholders(text: string | undefined): string | undefined {
  if (!text) {
    return text;
  }
  return text
    .split(/(`[^`]*`)/g)
    .map((part) => (part.startsWith('`') ? part : part.replace(/</g, '&lt;').replace(/>/g, '&gt;')))
    .join('');
}

/** API page generator: the default one, with placeholder-safe descriptions. */
export function createSafeApiPageMD(page: ApiPageMetadata): string {
  return createApiPageMD({
    ...page,
    api: {...page.api, description: escapePlaceholders(page.api.description)},
  });
}
