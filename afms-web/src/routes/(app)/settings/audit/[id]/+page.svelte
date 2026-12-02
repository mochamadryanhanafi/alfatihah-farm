<script lang="ts">
	import { dateTime } from '#lib/format/index';
	import { actorName, formatChangeValue } from '#lib/pengaturan/audit';
	import { AUDIT_ACTION_LABEL, AUDIT_ACTION_TONE, label } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import type { Change } from '#lib/pengaturan/types';

	let { data } = $props();
	const l = $derived(data.log);
	const columns: Column[] = [
		{ key: 'label', label: 'Kolom' },
		{ key: 'old', label: 'Nilai Lama' },
		{ key: 'new', label: 'Nilai Baru' }
	];
</script>

<a class="back" href="/settings/audit">← Kembali</a>
<PageHeader title="Detail Audit" subtitle={l?.record_label ?? undefined} />

<Notices sample={data.sample} loadError={data.loadError} sampleText="Endpoint audit belum tersedia di API, jadi catatan ini bukan data sebenarnya." />

{#if !l}
	<EmptyState icon="circle-alert" title="Catatan audit tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/audit">Kembali ke daftar</Button>
	</EmptyState>
{:else}
	<div class="stack">
		<Card>
			<dl class="grid">
				<div><dt>Waktu</dt><dd>{dateTime(l.occurred_at)}</dd></div>
				<div><dt>User</dt><dd>{actorName(l)}</dd></div>
				<div><dt>Aksi</dt><dd><Badge tone={AUDIT_ACTION_TONE[l.action] ?? 'neutral'}>{label(AUDIT_ACTION_LABEL, l.action)}</Badge></dd></div>
				<div><dt>Modul</dt><dd>{l.module}</dd></div>
				<div><dt>Record</dt><dd>{l.record_label ?? '—'} <span class="rt">({l.record_type})</span></dd></div>
				<div><dt>Alasan</dt><dd>{l.reason ?? '—'}</dd></div>
				<div><dt>IP</dt><dd>{l.ip ?? '—'}</dd></div>
				<div><dt>Perangkat</dt><dd>{l.user_agent ?? '—'}</dd></div>
				<div><dt>ID permintaan</dt><dd class="mono">{l.request_id}</dd></div>
			</dl>
		</Card>

		<Card pad={false}>
			<h2>Nilai Lama → Nilai Baru</h2>
			{#if !l.changes || l.changes.length === 0}
				<EmptyState icon="search" title="Tidak ada perubahan nilai" description="Aksi ini tidak mencatat perubahan field." />
			{:else}
				<DataTable {columns} rows={l.changes} rowKey={(c: Change) => c.field}>
					{#snippet cell(c: Change, col)}
						{#if col.key === 'label'}
							{c.label}
						{:else if c.is_redacted}
							<em>disembunyikan</em>
						{:else if col.key === 'old'}
							<del>{formatChangeValue(c.old)}</del>
						{:else}
							<ins>{formatChangeValue(c.new)}</ins>
						{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
	</div>
{/if}

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
	.stack {
		display: grid;
		gap: 20px;
	}
	.grid {
		display: grid;
		gap: 16px;
		margin: 0;
		grid-template-columns: 1fr;
	}
	@media (min-width: 760px) {
		.grid {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	dt {
		font: 500 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dd {
		margin: 2px 0 0;
		overflow-wrap: anywhere;
	}
	.rt {
		color: var(--color-text-secondary);
		font-size: 13px;
	}
	.mono {
		font: 400 12px/16px ui-monospace, SFMono-Regular, Menlo, monospace;
	}
	h2 {
		margin: 0;
		padding: 16px 16px 12px;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	del {
		color: var(--color-danger);
	}
	ins {
		color: var(--color-success);
		text-decoration: none;
		font-weight: 500;
	}
	em {
		color: var(--color-text-secondary);
	}
</style>
