import { api } from '#lib/server/api';
import { isNotImplemented, pickQuery } from '#lib/server/list';
import { paginateSample } from '#lib/server/sample';
import { failApi, failForm, fromResult, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleTokens } from '#lib/pengaturan/sample';
import type { ApiToken } from '#lib/pengaturan/types';
import { parseToken, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	await requirePermission(event.parent, 'api_token.manage');
	const query = pickQuery(event.url, ['cursor']);
	const r = await api<ApiToken[]>(event, '/v1/api-tokens', { query });
	if (r.ok) return { tokens: r.data, page: (r.page ?? {}) as { total?: number }, sample: false, loadError: null as string | null };
	if (isNotImplemented(r)) {
		const p = paginateSample(sampleTokens(), { cursor: query.cursor });
		return { tokens: p.items, page: p.page as { total?: number }, sample: true, loadError: null as string | null };
	}
	return { tokens: [] as ApiToken[], page: {} as { total?: number }, sample: false, loadError: fromResult(r, () => []).loadError };
};

export const actions: Actions = {
	/** Token baru: `secret` hanya ada di respons ini; dikembalikan ke halaman SEKALI, tidak disimpan & tidak di-log. */
	create: async (event) => {
		const values = toValues(await event.request.formData());
		const { errors, body } = parseToken(values);
		if (Object.keys(errors).length) return failForm(422, { errors, formError: 'Periksa isian yang ditandai.' }, values); // TODO(design)
		const r = await api<ApiToken & { secret?: string }>(event, '/v1/api-tokens', { method: 'POST', body });
		if (!r.ok) return failApi(r.error, values, ['name', 'expires_on']);
		return { created: { name: r.data.name, prefix: r.data.prefix, secret: r.data.secret ?? null } };
	},
	revoke: async (event) => {
		const values = toValues(await event.request.formData());
		const r = await api(event, `/v1/api-tokens/${encodeURIComponent(values.id ?? '')}`, { method: 'DELETE' });
		if (!r.ok) return failApi(r.error, {}, []);
		return { revoked: true };
	}
};
