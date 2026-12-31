// Pengaturan → Email (kontrak 07 §6.1.8).

export interface EmailSettings {
	configured: boolean;
	active: boolean;
	link_ready: boolean;
	host: string | null;
	port: number | null;
	username: string | null;
	password_set: boolean;
	sender_email: string | null;
	sender_name: string | null;
	tested_at: string | null;
	last_sent_at: string | null;
	last_error: string | null;
	last_error_at: string | null;
	require_first_login: boolean;
	require_change_code: boolean;
	first_login_pending: number;
}

export const PORTS = [
	{ value: '465', label: '465 (TLS)' },
	{ value: '587', label: '587 (STARTTLS)' },
	{ value: '2525', label: '2525 (STARTTLS)' }
];

export const SENDER_FIELDS = ['host', 'port', 'username', 'password', 'sender_email', 'sender_name', 'current_password'] as const;

/** Isian form → body PUT. Tidak menyaring: server mengembalikan galat per field. */
export function senderBody(v: Record<string, string | undefined>) {
	return {
		host: v.host ?? '',
		port: Number(v.port) || 0,
		username: v.username ?? '',
		password: v.password ?? '',
		sender_email: v.sender_email ?? '',
		sender_name: v.sender_name ?? '',
		current_password: v.current_password ?? ''
	};
}

export function emailStatus(e: EmailSettings): { text: string; tone: 'success' | 'warning' | 'neutral' } {
	if (!e.configured) return { text: 'Belum diatur', tone: 'neutral' };
	return e.active ? { text: 'Aktif', tone: 'success' } : { text: 'Belum dicoba', tone: 'warning' };
}

/** Banner di atas halaman; null = tidak ada masalah. */
export function emailWarning(e: EmailSettings): string | null {
	if (e.last_error) return `Pengiriman terakhir gagal: ${e.last_error}`;
	if (e.configured && !e.link_ready) return 'Alamat web belum diatur di server, jadi undangan dan lupa password belum bisa dikirim lewat email.';
	if (e.configured && !e.active && (e.require_first_login || e.require_change_code)) return 'Verifikasi email belum berlaku sampai email percobaan berhasil dikirim.';
	return null;
}
