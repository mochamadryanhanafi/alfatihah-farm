import type { RequestHandler } from './$types';
import { documentRedirect } from '#lib/sales-docs/load';

// PDF catatan jasa lama: GET /v1/documents/legacy-service-note/{id}; izin ditegakkan API.
export const GET: RequestHandler = (event) => documentRedirect(event, 'legacy-service-note', event.params.id);
