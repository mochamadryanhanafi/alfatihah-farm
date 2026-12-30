import { render } from 'svelte/server';
import { describe, expect, it } from 'vitest';
import DocumentFlow from './DocumentFlow.svelte';

const props = (extra = {}) => ({
	props: {
		order: { id: 'so1', number: 'SO-1', status: 'processing' },
		flow: { weigh_note: null, invoice: { id: 'i1', number: 'INV-1', status: 'paid', can_open: true }, receipt: null, delivery_note: null, shipment: null, completion_state: 'not_delivered' },
		...extra
	}
});

describe('Alur Dokumen', () => {
	it('langkah Surat Jalan menautkan pembuatan dari invoice bila diizinkan', () => {
		const href = '/delivery-notes/new?invoice_id=i1';
		expect(render(DocumentFlow, props({ createDeliveryHref: href }) as never).body).toContain(`href="${href}"`);
		expect(render(DocumentFlow, props() as never).body).not.toContain('Buat Surat Jalan');
	});
});
