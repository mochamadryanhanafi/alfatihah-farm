import type { RequestHandler } from './$types';
import { documentRedirect } from '#lib/sales-docs/load';

// Izin dokumen ditegakkan API (GET /v1/documents/invoice/{id}); tanpa sesi → 401 dari API.
export const GET: RequestHandler = (event) => documentRedirect(event, 'invoice', event.params.id);
