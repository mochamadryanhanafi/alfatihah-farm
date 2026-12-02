import { fail, redirect } from '@sveltejs/kit';
import type { Actions, PageServerLoad } from './$types';
import { handoverBody, isHandoverField, readHandover, validateHandover, type HandoverValues } from '#lib/kandang/createforms';
import { failStatus, jakartaToday, mapApiFail } from '#lib/kandang/formkit';
import { loadLookup, requirePermission } from '#lib/kandang/load.server';
import type { Handover } from '#lib/kandang/types';
import { api } from '#lib/server/api';

/** Jam sekarang zona Asia/Jakarta (HH:MM) untuk nilai awal form. */
function jakartaTime(now = new Date()): string {
	return new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Jakarta', hour: '2-digit', minute: '2-digit', hour12: false }).format(now);
}

interface UserRow {
	id: string;
	name: string;
	is_active?: boolean;
}

export const load: PageServerLoad = async (event) => {
	const { permissions } = await event.parent();
	requirePermission(permissions, 'handover.manage');
	const [pens, shifts, me, users] = await Promise.all([
		loadLookup(event, 'pens', {}, () => []),
		loadLookup(event, 'shifts', {}, () => []),
		api<{ id: string; name: string }>(event, '/v1/me', { farm: false }),
		// Pemilih petugas penerima memakai ID PENGGUNA. Kontrak tidak menyediakan lookup pengguna (03 §6 A26; lookup `employees` memberi ID pegawai),
		// jadi daftar hanya tersedia bagi pemegang `user.view`; selain itu form meminta ID pengguna secara manual.
		api<UserRow[]>(event, '/v1/users', { query: { status: 'active', limit: 100 } })
	]);
	const myId = me.ok ? me.data.id : '';
	const receivers = users.ok ? users.data.filter((u) => u.id !== myId).map((u) => ({ id: u.id, label: u.name })) : null;
	const penId = event.url.searchParams.get('pen_id') ?? '';
	const values: HandoverValues = {
		date: jakartaToday(),
		handover_time: jakartaTime(),
		from_shift_id: '',
		to_shift_id: '',
		receiver_id: '',
		pen_id: pens.some((p) => p.id === penId) ? penId : '',
		block_id: '',
		physical_count: '',
		sick_count: '0',
		quarantine_count: '0',
		dead_count: '0',
		feed_status: 'sufficient',
		water_status: 'sufficient',
		issue: '',
		follow_up: '',
		notes: ''
	};
	return { values, pens, shifts, receivers, giver: me.ok ? me.data.name : '', today: jakartaToday(), idem: crypto.randomUUID() };
};

export const actions: Actions = {
	default: async (event) => {
		// Izin ditegakkan API (403 → banner); load sudah menolak akun tanpa handover.manage.
		const fd = await event.request.formData();
		const values = readHandover(fd);

		// Validasi saat simpan: semua galat sekaligus (pesan persis kontrak 03 §5.3.2).
		const errors = validateHandover(values);
		if (Object.keys(errors).length) return fail(422, { values, errors, banner: 'Ada isian yang belum benar.', extra: [] as string[] });

		const r = await api<Handover>(event, '/v1/handovers', { method: 'POST', body: handoverBody(values), idempotencyKey: String(fd.get('idem') ?? '') || undefined });
		if (!r.ok) {
			const m = mapApiFail(r.error, isHandoverField);
			return fail(failStatus(r.error), { values, errors: m.errors, banner: m.banner, extra: m.extra });
		}
		redirect(303, `/handovers/${encodeURIComponent(r.data.id)}?saved=1`);
	}
};
