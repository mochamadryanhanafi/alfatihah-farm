import type { RequestHandler } from './$types';
import { previewProxy } from '#lib/penjualan/so/form.server';

// Proxy POST pratinjau (POST /v1/sales-orders/preview): tidak menulis apa pun.
export const POST: RequestHandler = async (event) => {
	return previewProxy(event);
};
