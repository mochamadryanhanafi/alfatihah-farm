// Pemeriksaan izin untuk rute yang tidak melewati layout (endpoint +server dan form action).
import { error, type RequestEvent } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { FORBIDDEN_MESSAGE } from '#lib/pengaturan/guard.server';
import { api } from './api';
import { hasSession } from './session';
import type { Me } from '#lib/types';

type Ev = Parameters<typeof api>[0] & Pick<RequestEvent, 'locals' | 'cookies'>;

/** Wajib login dan memiliki `permission` di farm aktif; selain itu melempar 401/403. */
export async function requireFarmPermission(event: Ev, permission: string): Promise<void> {
	if (!hasSession(event.cookies)) error(401, 'Sesi berakhir. Masuk kembali.', { code: 'unauthenticated' });
	const me = await api<Me>(event, '/v1/me', { farm: false });
	if (!me.ok) error(me.error.status || 503, me.error.message, { code: me.error.code });
	const farm = me.data.farms.find((f) => f.id === event.locals.farmId) ?? me.data.farms[0];
	if (!farm || !can(farm.permissions, permission)) error(403, FORBIDDEN_MESSAGE, { code: 'forbidden' });
}
