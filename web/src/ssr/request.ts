import { createIsomorphicFn } from '@tanstack/react-start';
import { getRequest } from '@tanstack/react-start/server';
import { nonceOf } from './nonce';

/** Nonce of the page being rendered; always undefined in the browser. */
export const renderNonce = createIsomorphicFn()
  .server((): string | undefined => nonceOf(getRequest()))
  .client((): string | undefined => undefined);
