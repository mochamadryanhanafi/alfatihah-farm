// Aksi status tugas (server). Endpoint: kontrak 06 §5.6. Server sumber kebenaran: transisi status diputuskan API.
import { fail, type RequestEvent } from '@sveltejs/kit';
import { uploadPhoto } from '#lib/dokumen/foto.server';
import type { FormResult } from './forms';
import { UUID, write } from './write.server';

export type TaskAction = 'start' | 'complete' | 'verify' | 'reject' | 'cancel' | 'reopen';

const SUCCESS: Record<TaskAction, string> = {
	start: 'Tugas dimulai.',
	complete: 'Tugas ditandai selesai.',
	verify: 'Tugas diverifikasi.',
	reject: 'Tugas ditolak, perlu perbaikan.',
	cancel: 'Tugas dibatalkan.',
	reopen: 'Tugas dibuka lagi.'
};

/** Isi body per aksi dari form. `reject` memerlukan `note`, `cancel` memerlukan `reason`; sisanya opsional. */
export function taskBody(action: TaskAction, form: FormData): Record<string, string | null> {
	const text = (k: string) => {
		const v = form.get(k);
		return typeof v === 'string' && v.trim() !== '' ? v.trim() : null;
	};
	if (action === 'complete' || action === 'verify') return { note: text('note') };
	if (action === 'reject') return { note: text('note') ?? '' };
	if (action === 'cancel') return { reason: text('reason') ?? '' };
	return {};
}

const KNOWN = ['note', 'reason', 'photo_upload_id'] as const;

export async function runTaskAction(event: RequestEvent, id: string, action: TaskAction, body: Record<string, string | null>, idem?: string) {
	const r = await write<unknown>(event, { path: `/v1/tasks/${id}/${action}`, method: 'POST', body, known: KNOWN, values: {}, action, idem });
	if (r.ok) return { ok: true, action, message: SUCCESS[action] } satisfies FormResult;
	return r.failure;
}

const ACTIONS: TaskAction[] = ['start', 'complete', 'verify', 'reject', 'cancel', 'reopen'];

/** Satu handler per aksi untuk `export const actions`. */
export function taskActions(only: TaskAction[] = ACTIONS) {
	const out: Record<string, (event: RequestEvent) => Promise<FormResult | ReturnType<typeof fail>>> = {};
	for (const a of only) {
		out[a] = async (event) => {
			const form = await event.request.formData();
			const id = form.get('id');
			if (typeof id !== 'string' || !UUID.test(id)) return fail(400, { ok: false, action: a, banner: 'Tugas tidak dikenali.', errors: {} } satisfies FormResult);
			const idem = form.get('idem');
			const body = taskBody(a, form);
			// Foto bukti (task_proof): diunggah lebih dulu lewat BFF; id-nya dikirim sebagai `photo_upload_id` (kontrak 06 §5.6).
			if (a === 'complete') {
				const up = await uploadPhoto(event, form, 'photo', 'task_proof');
				if (up.kind === 'error') return fail(up.status, { ok: false, action: a, banner: up.message, errors: { photo_upload_id: up.message } } satisfies FormResult);
				if (up.kind === 'ok') body.photo_upload_id = up.id;
			}
			return runTaskAction(event, id, a, body, typeof idem === 'string' ? idem : undefined);
		};
	}
	return out;
}
