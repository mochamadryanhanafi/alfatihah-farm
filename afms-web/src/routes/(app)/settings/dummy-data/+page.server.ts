import { fail } from '@sveltejs/kit';
import { can } from '#lib/auth/can';
import { requirePermission } from '#lib/pengaturan/guard.server';
import { dummyDir, listDummy, MAX_UPLOAD_BYTES, normalizeUpload, replaceDummy, UPLOAD_LIMITS, UploadError } from '#lib/server/dummy';
import { requireFarmPermission } from '#lib/server/permission';
import { readZip, ZipError } from '#lib/server/zip';
import type { Actions, PageServerLoad } from './$types';

export const load: PageServerLoad = async (event) => {
	const permissions = await requirePermission(event.parent, 'system.view');
	return {
		listing: await listDummy(event),
		// Unggah hanya bila folder ada di server (Node) dan akun berhak mengelola sistem.
		canUpload: can(permissions, 'system.manage') && (await dummyDir(event)) !== null,
		maxUploadMb: MAX_UPLOAD_BYTES / 1024 / 1024
	};
};

export const actions: Actions = {
	upload: async (event) => {
		await requireFarmPermission(event, 'system.manage');
		const form = await event.request.formData();
		const file = form.get('file');
		if (!(file instanceof File) || file.size === 0) return fail(422, { uploadError: 'Pilih berkas ZIP terlebih dahulu.' });
		if (file.size > MAX_UPLOAD_BYTES) return fail(422, { uploadError: `Berkas terlalu besar (maksimal ${MAX_UPLOAD_BYTES / 1024 / 1024} MB).` });
		const existing = (await listDummy(event)).files;
		if (existing > 0 && form.get('confirm') !== 'on') return fail(422, { uploadError: 'Centang konfirmasi: isi folder saat ini akan diganti seluruhnya.' });
		try {
			const entries = normalizeUpload(readZip(new Uint8Array(await file.arrayBuffer()), UPLOAD_LIMITS));
			const written = await replaceDummy(event, entries);
			return { uploaded: written };
		} catch (e) {
			if (e instanceof ZipError || e instanceof UploadError) return fail(422, { uploadError: e.message });
			throw e;
		}
	}
};
