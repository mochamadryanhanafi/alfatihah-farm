<script lang="ts">
	import { date, rupiah, weight } from '#lib/format/index';
	import DocLink from './DocLink.svelte';
	import { COMPLETION_STATE, docEntry } from './labels';
	import Badge from '#lib/ui/Badge.svelte';
	import type { DocRef, DocumentFlow, SalesOrderDetail } from './types';

	// Alur Dokumen: SO → Nota Timbang → Invoice → Kwitansi → Surat Jalan → Pengiriman → Selesai (DESIGN.md §9.2).
	// Semua dari `document_flow` + `can_open`; tidak ada status/angka yang dihitung di klien.
	let {
		order,
		flow,
		createDeliveryHref
	}: {
		order: Pick<SalesOrderDetail, 'id' | 'number' | 'status'>;
		flow: DocumentFlow;
		/** Terisi bila server mengizinkan `create_delivery_note`. */
		createDeliveryHref?: string;
	} = $props();

	interface Step {
		key: string;
		title: string;
		ref: DocRef | null | undefined;
		base: string;
		kind: string;
		meta: string[];
	}

	const steps = $derived.by<Step[]>(() => {
		const wn = flow.weigh_note;
		const inv = flow.invoice;
		const rc = flow.receipt;
		const dn = flow.delivery_note;
		const sh = flow.shipment;
		return [
			{ key: 'so', title: 'Sales Order', ref: { id: order.id, number: order.number, status: order.status, can_open: false }, base: '/sales-orders', kind: 'sales_order', meta: [] },
			{
				key: 'wn',
				title: 'Nota Timbang',
				ref: wn,
				base: '/weighing-notes',
				kind: 'weigh_note',
				meta: [wn?.head_count !== undefined ? `${wn.head_count} ekor` : '', wn?.total_weight_g ? weight(wn.total_weight_g) : ''].filter(Boolean)
			},
			{ key: 'inv', title: 'Invoice', ref: inv, base: '/invoices', kind: 'invoice', meta: [inv?.total_amount != null ? rupiah(inv.total_amount) : ''].filter(Boolean) },
			{ key: 'rc', title: 'Kwitansi', ref: rc, base: '/receipts', kind: 'receipt', meta: [rc?.amount != null ? rupiah(rc.amount) : ''].filter(Boolean) },
			{ key: 'dn', title: 'Surat Jalan', ref: dn, base: '/delivery-notes', kind: 'delivery_note', meta: [dn?.date ? date(dn.date) : ''].filter(Boolean) },
			{ key: 'sh', title: 'Pengiriman', ref: sh, base: '/shipments', kind: 'shipment', meta: [sh?.date ? date(sh.date) : ''].filter(Boolean) }
		];
	});
	const done = $derived(COMPLETION_STATE[flow.completion_state]);
</script>

<ol class="flow">
	{#each steps as s, i (s.key)}
		{@const made = Boolean(s.ref?.number)}
		<li class:made>
			<span class="dot" aria-hidden="true">{i + 1}</span>
			<div class="txt">
				<span class="t">{s.title}</span>
				{#if s.key === 'so'}
					<span class="n">{order.number}</span>
				{:else if made && s.ref}
					<span class="n">
						<DocLink base={s.base} number={s.ref.number} id={s.ref.id} canOpen={s.ref.can_open} />
						{#if s.ref.status}{@const e = docEntry(s.kind, s.ref.status)}<Badge tone={e.tone}>{e.label}</Badge>{/if}
					</span>
					{#if s.meta.length}<span class="m">{s.meta.join(' · ')}</span>{/if}
				{:else}
					<span class="none">Belum dibuat</span>
					{#if s.key === 'dn' && createDeliveryHref}<span class="n"><a href={createDeliveryHref}>Buat Surat Jalan</a></span>{/if}
				{/if}
			</div>
		</li>
	{/each}
	<li class="made last">
		<span class="dot" aria-hidden="true">7</span>
		<div class="txt">
			<span class="t">Selesai</span>
			<span class="m" class:ok={done?.tone === 'success'}>{done ? done.text : flow.completion_state}</span>
		</div>
	</li>
</ol>

<style>
	.flow {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0;
	}
	li {
		position: relative;
		display: grid;
		grid-template-columns: 28px minmax(0, 1fr);
		gap: 12px;
		padding-bottom: 14px;
	}
	li:not(.last)::before {
		content: '';
		position: absolute;
		left: 13px;
		top: 28px;
		bottom: 0;
		width: 2px;
		background: var(--color-border);
	}
	.dot {
		width: 28px;
		height: 28px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border-radius: 50%;
		border: var(--border-width) solid var(--color-border);
		background: var(--color-surface-muted);
		color: var(--color-text-secondary);
		font: 600 12px/16px var(--font-sans);
	}
	.made .dot {
		background: var(--color-brand-100);
		border-color: var(--color-brand-600);
		color: var(--color-brand-700);
	}
	.txt {
		display: grid;
		gap: 2px;
		min-width: 0;
	}
	.t {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.n {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		font-weight: 600;
	}
	.m {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.m.ok {
		color: var(--color-success);
	}
	.none {
		color: var(--color-text-secondary);
	}
</style>
