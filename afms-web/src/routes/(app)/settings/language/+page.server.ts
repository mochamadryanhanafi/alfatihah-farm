import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { failApi, failForm, loadApi, requirePermission } from '#lib/pengaturan/guard.server';
import { sampleLanguage } from '#lib/pengaturan/sample';
import type { LanguageSettings } from '#lib/pengaturan/types';
import { parseLanguage, toValues } from '#lib/pengaturan/validate';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'settings.view');
	const r = await loadApi<LanguageSettings>(event, '/v1/settings/language', sampleLanguage);
	return { settings: r.data, sample: r.sample, loadError: r.loadError, canManage: can(permissions, 'settings.manage') };
};

export const actions: Actions = {
	default: async (event) => {
		const values = toValues(await event.request.formData());
		// Daftar bahasa yang didukung berasal dari server (GET); di sini hanya id/en dari kontrak.
		const { errors, body } = parseLanguage(values, ['id', 'en']);
		if (Object.keys(errors).length) return failForm(422, { errors }, values);
		const r = await api(event, '/v1/settings/language', { method: 'PATCH', body: { version: Number(values.version), ...body } });
		if (!r.ok) return failApi(r.error, values, ['default_language']);
		return { saved: true };
	}
};
