import type { RequestHandler } from './$types';
import { documentRedirect } from '#lib/sales-docs/load';

// Izin dokumen ditegakkan API (GET /v1/documents/receipt/{id}); tanpa sesi → 401 dari API.
export const GET: RequestHandler = (event) => documentRedirect(event, 'receipt', event.params.id);
