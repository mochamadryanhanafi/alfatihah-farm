// Helper murni Beranda Denah (tanpa akses jaringan).
import { can } from '#lib/auth/can';
import type { HomeTarget } from './types';

/**
 * Beranda Denah untuk peran lapangan: boleh melihat kandang, tanpa izin keuangan.
 * Penentu akhirnya tetap `variant === 'manager'` dari `GET /v1/home` (dipilih server); ini saringan izin
 * yang bisa dihitung tanpa memanggil API (menu & tab bawah). Bukan perbandingan nama peran.
 */
export function isFieldManager(permissions: readonly string[]): boolean {
	return can(permissions, 'farm.view') && !can(permissions, 'finance.view');
}

/**
 * Tujuan butir *Perlu Perhatian* (`target.screen` = ID layar Android) → rute web, untuk kunci varian `manager`
 * (01 §3.5). Parameter diterjemahkan ke nama saringan halaman web. Layar tak dikenal → null (baris tanpa tautan).
 * TODO(design): pemetaan layar → rute web belum ada di kontrak; ikuti lib/nav.ts.
 */
export function attentionHref(target: HomeTarget | null | undefined): string | null {
	if (!target) return null;
	const id = target.id ? encodeURIComponent(target.id) : '';
	const p = target.params ?? {};
	switch (target.screen) {
		case 'AFMS-704':
			return p.status === 'overdue' ? '/tasks?status_group=overdue' : '/tasks';
		case 'AFMS-301':
			return '/feed';
		case 'AFMS-209':
			return id ? `/handovers/${id}` : '/handovers';
		case 'AFMS-509':
			return p.status ? `/invoices?status=${encodeURIComponent(p.status)}` : '/invoices';
		case 'AFMS-106':
			return '/weighings';
		case 'AFMS-202':
			return id ? `/barns/${id}` : '/barns';
		default:
			return null;
	}
}

/** Aksi Cepat beranda manajer (01 §3.6): label & rute web. Kunci lain diabaikan. */
export const QUICK_ACTIONS: Record<string, { label: string; href: string; icon: string }> = {
	scan_qr: { label: 'Scan QR', href: '/scan', icon: 'scan-line' },
	weigh: { label: 'Timbang', href: '/weighings/new', icon: 'scale' },
	health: { label: 'Kesehatan', href: '/health/new', icon: 'stethoscope' },
	transfer: { label: 'Mutasi', href: '/transfers/new', icon: 'arrow-right-left' }
};

/** Kandang terpilih dari `?kandang=`; tak dikenal/kosong → kandang pertama. */
export function pickPen<P extends { id: string }>(pens: readonly P[], wanted: string | null): P | null {
	return pens.find((p) => p.id === wanted) ?? pens[0] ?? null;
}
