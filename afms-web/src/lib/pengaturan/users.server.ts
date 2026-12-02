// Data pendukung form User: farm yang boleh dikelola pemanggil + daftar role.
import { can } from '#lib/auth/can';
import type { FarmAccess } from '#lib/types';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { sampleRoles } from './sample';
import type { Role } from './types';

type Ev = Parameters<typeof api>[0];

export async function loadUserFormData(event: Ev, farms: FarmAccess[]): Promise<{ farms: { id: string; name: string }[]; roles: { id: string; name: string }[]; rolesNote: string | null; sample: boolean }> {
	// Hanya farm tempat pemanggil memegang `user.manage` (kontrak §6.3.1: memberships).
	const manageable = farms.filter((f) => can(f.permissions, 'user.manage')).map((f) => ({ id: f.id, name: f.name }));
	const r = await api<Role[]>(event, '/v1/roles');
	if (r.ok) return { farms: manageable, roles: r.data.map((x) => ({ id: x.id, name: x.name })), rolesNote: null, sample: false };
	if (isNotImplemented(r)) return { farms: manageable, roles: sampleRoles().map((x) => ({ id: x.id, name: x.name })), rolesNote: null, sample: true };
	return { farms: manageable, roles: [], rolesNote: r.error.message, sample: false };
}
