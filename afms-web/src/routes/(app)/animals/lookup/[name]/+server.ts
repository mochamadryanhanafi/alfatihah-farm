import { lookupGet } from '#lib/ternakform/lookup.server';
import type { RequestHandler } from './$types';

/** Pemilih form Ternak (GET /v1/lookups/{name}) lewat BFF — lihat lib/ternakform/lookup.server.ts. */
export const GET: RequestHandler = (event) => lookupGet(event, event.params.name);
