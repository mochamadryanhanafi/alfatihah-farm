import { error, redirect } from '@sveltejs/kit';
import type { RequestHandler } from './$types';
import { api } from '#lib/server/api';
import { safeNext, setFarm } from '#lib/server/session';
import type { Me } from '#lib/types';

// POST /farm — ganti farm aktif. Farm harus salah satu farm milik pengguna (dicek ke /v1/me).
export const POST: RequestHandler = async (event) => {
	const form = await event.request.formData();
	const farmId = String(form.get('farm_id') ?? '');
	const next = safeNext(String(form.get('next') ?? ''));

	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	if (!me.data.farms.some((f) => f.id === farmId)) error(403, 'Anda tidak terdaftar di farm itu.', { code: 'farm_forbidden' });

	setFarm(event.cookies, farmId);
	redirect(303, next);
};
