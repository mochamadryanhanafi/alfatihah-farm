import type { RequestHandler } from './$types';
import { lookupProxy } from '#lib/penjualan/so/form.server';

// Proxy GET sumber item & lookup untuk formulir Sales Order (browser tidak memegang token).
export const GET: RequestHandler = async (event) => {
	return lookupProxy(event);
};
