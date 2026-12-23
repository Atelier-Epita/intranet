import { describe, it } from 'vitest';
import { expectRequests } from '../test/endpoints';
import * as api from './documents';

const D = '/v1/members/documents';

describe('documents endpoints', () => {
  it('calls the management and signature routes', () =>
    expectRequests([
      [() => api.listDocuments({ archived: true }), `GET ${D}`, undefined, { archived: 'true' }],
      [() => api.getDocument('d/1'), `GET ${D}/d%2F1`],
      [
        () => api.createDocument({ title: 'T', blocking: true }),
        `POST ${D}`,
        { title: 'T', blocking: true },
      ],
      [() => api.updateDocument('d1', { archived: true }), `PATCH ${D}/d1`, { archived: true }],
      [
        () => api.listVersions('d1', { limit: 5 }),
        `GET ${D}/d1/versions`,
        undefined,
        { limit: '5' },
      ],
      [
        () => api.listSignatories({ id: 'd1', state: 'missing' }),
        `GET ${D}/d1/signatories`,
        undefined,
        { state: 'missing' },
      ],
      [() => api.listMyDocuments(), `GET ${D}/me`],
      [() => api.requestDocumentSignature('d1'), `POST ${D}/d1/signature`],
      [() => api.getDocumentSession('d1'), `GET ${D}/d1/signature`],
      [() => api.refreshDocumentSignature('d1'), `POST ${D}/d1/signature/refresh`],
    ]));
});
