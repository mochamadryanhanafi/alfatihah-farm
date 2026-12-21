// Pemuatan katalog izin untuk matriks Hak Akses.
import { api } from '#lib/server/api';
import { fromResult } from './guard.server';
import type { PermissionModule } from './types';

type Ev = Parameters<typeof api>[0];

/** GET /v1/permissions (role.view). Galat apa pun → `loadError` (tanpa katalog contoh). */
export async function loadPermissionCatalog(event: Ev, _permissions?: string[]): Promise<{ catalog: PermissionModule[]; sample: boolean; loadError: string | null }> {
	const r = await api<PermissionModule[]>(event, '/v1/permissions');
	const l = fromResult(r);
	return { catalog: l.data ?? [], sample: l.sample, loadError: l.loadError };
}
