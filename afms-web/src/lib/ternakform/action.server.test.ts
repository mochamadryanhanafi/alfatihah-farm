import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { RequestEvent } from '@sveltejs/kit';

const uploadFile = vi.hoisted(() => vi.fn());
vi.mock('#lib/impor/upload.server', async (original) => ({ ...(await original<object>()), uploadFile }));

import { uploadOptional } from './action.server';

const event = {} as RequestEvent;
const form = (file?: File) => {
	const fd = new FormData();
	if (file) fd.set('photo', file);
	return fd;
};
const photo = () => new File([new Uint8Array([1, 2, 3])], 'foto.jpg', { type: 'image/jpeg' });

describe('uploadOptional', () => {
	beforeEach(() => {
		uploadFile.mockReset();
		uploadFile.mockResolvedValue({ ok: true, data: { id: 'u1', content_type: 'image/jpeg', size: 3 } });
	});

	it('bukti kematian memakai mortality_proof, foto ternak livestock_document', async () => {
		expect(await uploadOptional(event, form(photo()), 'mortality_proof')).toEqual({ id: 'u1' });
		expect(await uploadOptional(event, form(photo()))).toEqual({ id: 'u1' });
		expect(uploadFile.mock.calls.map((c) => c[2])).toEqual(['mortality_proof', 'livestock_document']);
	});

	it('tanpa foto tidak mengunggah', async () => {
		expect(await uploadOptional(event, form())).toEqual({});
		expect(uploadFile).not.toHaveBeenCalled();
	});
});
