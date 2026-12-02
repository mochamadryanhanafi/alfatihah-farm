import { error } from '@sveltejs/kit';
import type { PageServerLoad } from './$types';
import { can } from '#lib/auth/can';
import { api } from '#lib/server/api';
import { isNotImplemented } from '#lib/server/list';
import { TRACE_TYPE } from '#lib/umum/labels';
import { SAMPLE_SCAN_CODE, sampleScan, sampleTrace } from '#lib/umum/sample';
import type { ScanMatch, TraceResult } from '#lib/umum/types';

const TRACE_TYPES = Object.values(TRACE_TYPE);

export const load: PageServerLoad = async (event) => {
	const { url, parent } = event;
	const { permissions } = await parent();
	if (!can(permissions, 'scan.use')) {
		error(403, 'Anda tidak memiliki akses. Halaman ini tidak termasuk hak akses akun Anda. Hubungi admin farm bila Anda memerlukannya.', { code: 'forbidden' });
	}

	const code = (url.searchParams.get('code') ?? '').trim().slice(0, 64);
	const source = url.searchParams.get('source') === 'camera' ? 'camera' : 'manual';
	const traceType = url.searchParams.get('trace') ?? '';
	const traceId = url.searchParams.get('tid') ?? '';

	let matches: ScanMatch[] = [];
	let notFound: string | null = null;
	let hint: string | null = null;
	let sample = false;
	let loadError: string | null = null;

	if (code) {
		const r = await api<ScanMatch[]>(event, '/v1/scan/identify', { query: { code, source } });
		if (r.ok) matches = r.data;
		else if (isNotImplemented(r)) {
			sample = true;
			matches = sampleScan(code, permissions);
			if (!matches.length) notFound = `Kode "${code.toUpperCase()}" tidak ditemukan.`;
		} else if (r.error.status === 404) notFound = r.error.message;
		else if (r.error.status === 422) hint = r.error.fields[0]?.message ?? r.error.message;
		else loadError = r.error.message;
	}

	let trace: TraceResult | null = null;
	let traceError: string | null = null;
	if (traceType && traceId) {
		if (!TRACE_TYPES.includes(traceType) || !can(permissions, 'trace.view')) {
			// TODO(design): teks galat trace belum ada di DESIGN.md
			traceError = 'Trace tidak dapat dibuka untuk jenis ini atau akun Anda belum punya hak aksesnya.';
		} else {
			const r = await api<TraceResult>(event, `/v1/traces/${traceType}/${encodeURIComponent(traceId)}`);
			if (r.ok) trace = r.data;
			else if (isNotImplemented(r)) {
				sample = true;
				trace = sampleTrace(traceType, traceId, permissions);
				if (!trace) traceError = `Trace contoh hanya tersedia untuk kode ${SAMPLE_SCAN_CODE}.`;
			} else traceError = r.error.status === 404 ? 'Data tidak ditemukan. Data yang Anda buka mungkin sudah dihapus atau dipindahkan.' : r.error.message;
		}
	}

	return { code, source, matches, notFound, hint, sample, loadError, trace, traceError, sampleCode: SAMPLE_SCAN_CODE };
};
