import { fail } from '@sveltejs/kit';
import { api } from '#lib/server/api';
import type { CodePurpose, CodeResult } from './emailCode';

/** Server action "Kirim Kode". */
export async function sendCode(event: Parameters<typeof api>[0], purpose: CodePurpose) {
	const r = await api<{ email_masked: string; resend_after: number }>(event, '/v1/me/email-code', { method: 'POST', body: { purpose }, farm: false });
	if (r.ok) return { action: 'code' as const, code: { sent: r.data.email_masked, wait: r.data.resend_after } satisfies CodeResult as CodeResult };
	// Setelah gagal kirim, server tetap memberi jeda 60 detik.
	const wait = r.error.retryAfter ?? (r.error.code === 'email_failed' ? 60 : 0);
	return fail(r.error.status || 503, { action: 'code' as const, code: { message: r.error.message, wait } satisfies CodeResult as CodeResult });
}
