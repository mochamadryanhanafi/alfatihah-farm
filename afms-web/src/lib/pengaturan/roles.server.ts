// Pemuatan katalog izin untuk matriks Hak Akses.
import { api } from '#lib/server/api';
import { fromResult } from './guard.server';
import { samplePermissions } from './sample';
import type { PermissionModule } from './types';

type Ev = Parameters<typeof api>[0];

/** GET /v1/permissions (role.view). 501 → katalog contoh dengan `grantable` menurut izin pemanggil. */
export async function loadPermissionCatalog(event: Ev, permissions: string[]): Promise<{ catalog: PermissionModule[]; sample: boolean; loadError: string | null }> {
	const r = await api<PermissionModule[]>(event, '/v1/permissions');
	const l = fromResult(r, () => samplePermissions(permissions));
	return { catalog: l.data ?? [], sample: l.sample, loadError: l.loadError };
}
