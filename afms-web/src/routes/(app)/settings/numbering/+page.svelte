<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from '#lib/pengaturan/enhance';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import { NUMBERING_DOC_LABEL, NUMBERING_DOC_ORDER, NUMBERING_STYLE_EXAMPLE, NUMBERING_STYLE_LABEL } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);

	const s = $derived(data.settings);
	const val = (name: string, fallback: string | null | undefined) => (form?.values?.[name] ?? fallback ?? '') as string;
	const err = (name: string) => form?.errors?.[name];

	// svelte-ignore state_referenced_locally
	let examples = $state<Record<string, string>>({ ...(data.settings?.examples ?? {}) });
	let previewNote = $state<string | null>(null);
	// svelte-ignore state_referenced_locally
	let style = $state<string>(form?.values?.style ?? data.settings?.style ?? 'simple');
	let timer: ReturnType<typeof setTimeout> | undefined;
	let ctrl: AbortController | undefined;

	// Pratinjau langsung (debounce): server yang menghitung contoh nomor, bukan klien.
	function onChange(e: Event) {
		const formEl = (e.currentTarget as HTMLElement).closest('form') ?? (e.currentTarget as HTMLFormElement);
		style = (new FormData(formEl).get('style') as string) ?? style;
		clearTimeout(timer);
		timer = setTimeout(async () => {
			ctrl?.abort();
			ctrl = new AbortController();
			try {
				const fd = new FormData(formEl);
				const res = await fetch('/settings/numbering/preview', { method: 'POST', body: fd, signal: ctrl.signal });
				const j = await res.json();
				if (res.ok && j.examples) {
					examples = j.examples;
					previewNote = null;
				} else if (res.status === 501) previewNote = 'Pratinjau belum tersedia: endpoint belum tersedia di API.';
				else if (res.status === 422 && j.errors) previewNote = 'Pratinjau menunggu isian yang valid.'; // TODO(design)
				else previewNote = j.error ?? 'Pratinjau gagal dimuat.';
			} catch (x) {
				if ((x as Error).name !== 'AbortError') previewNote = 'Pratinjau gagal dimuat.';
			}
		}, 400);
	}
</script>

<PageHeader title="Nomor Dokumen" subtitle="Format penomoran dokumen penjualan. Nomor yang sudah terbit tidak berubah." />

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form?.saved ? 'Pengaturan disimpan.' : null} />

{#if !s}
	<EmptyState icon="circle-alert" title="Pengaturan tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/numbering">Coba lagi</Button>
	</EmptyState>
{:else}
	{#key s.version}
		<form method="POST" novalidate use:enhance={submitWith((b) => (busy = b))} oninput={onChange} onchange={onChange} class="stack">
			<input type="hidden" name="version" value={s.version} />
			<fieldset disabled={!data.canManage}>
				<div class="stack">
					<FormSection title="Gaya Penomoran">
						<div class="styles span" role="radiogroup" aria-label="Gaya Penomoran">
							{#each ['simple', 'formal'] as k (k)}
								<label class="opt" class:on={style === k}>
									<input type="radio" name="style" value={k} checked={style === k} />
									<span><strong>{NUMBERING_STYLE_LABEL[k]}</strong><code>{NUMBERING_STYLE_EXAMPLE[k]}</code></span>
								</label>
							{/each}
						</div>
						{#if err('style')}<p class="e span" role="alert">{err('style')}</p>{/if}
						<PgField label="Kode tetap (gaya formal)" name="formal_fixed_code" value={val('formal_fixed_code', s.formal_fixed_code)} error={err('formal_fixed_code')} hint="Bagian tetap gaya formal, mis. SI/AFB." />
					</FormSection>

					<FormSection title="Prefix per Dokumen" cols={3}>
						{#each NUMBERING_DOC_ORDER as d (d)}
							<div class="doc">
								<PgField label={NUMBERING_DOC_LABEL[d]} name={`prefixes.${d}`} value={val(`prefixes.${d}`, s.prefixes[d])} error={err(`prefixes.${d}`)} />
								<p class="ex" aria-live="polite">Contoh nomor berikutnya: <code>{examples[d] ?? '—'}</code></p>
							</div>
						{/each}
					</FormSection>
				</div>
			</fieldset>
			{#if previewNote}<p class="note" role="status">{previewNote}</p>{/if}
			{#if data.canManage}
				<div class="foot"><Button type="submit" {busy}>Simpan</Button></div>
			{/if}
		</form>
	{/key}
{/if}

<style>
	.stack {
		display: grid;
		gap: 20px;
	}
	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		min-width: 0;
	}
	.styles {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
	}
	.opt {
		display: flex;
		gap: 10px;
		align-items: flex-start;
		min-height: 44px;
		padding: 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		cursor: pointer;
	}
	.opt.on {
		border: 2px solid var(--color-brand-600);
		background: var(--color-brand-100);
	}
	.opt input {
		margin-top: 4px;
		accent-color: var(--color-brand-600);
	}
	.opt span {
		display: grid;
		gap: 2px;
	}
	code {
		font: 500 13px/18px ui-monospace, SFMono-Regular, Menlo, monospace;
		color: var(--color-text-secondary);
	}
	.doc {
		display: grid;
		gap: 6px;
	}
	.ex,
	.note {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.e {
		margin: 0;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
	.foot {
		display: flex;
	}
</style>
