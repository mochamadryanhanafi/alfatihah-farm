import type { RequestHandler } from './$types';
import { documentRedirect } from '#lib/sales-docs/load';

// Izin dokumen ditegakkan API (GET /v1/documents/delivery-note/{id}, sales.view); tanpa sesi → 401 dari API.
export const GET: RequestHandler = (event) => documentRedirect(event, 'delivery-note', event.params.id);
