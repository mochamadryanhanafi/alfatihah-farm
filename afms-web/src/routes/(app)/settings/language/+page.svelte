<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from '#lib/pengaturan/enhance';
	import FormSection from '#lib/pengaturan/FormSection.svelte';
	import { label, LANGUAGE_LABEL } from '#lib/pengaturan/labels';
	import Notices from '#lib/pengaturan/Notices.svelte';
	import PgField from '#lib/pengaturan/PgField.svelte';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	let busy = $state(false);
	const s = $derived(data.settings);
</script>

<PageHeader title="Bahasa" subtitle="Bahasa tampilan sistem. Setiap user dapat mengganti bahasa sendiri lewat tombol ID | EN di bagian atas." />

<Notices sample={data.sample} loadError={data.loadError} formError={form?.formError} success={form?.saved ? 'Pengaturan disimpan.' : null} />

{#if !s}
	<EmptyState icon="circle-alert" title="Pengaturan tidak dapat dimuat" description={data.loadError ?? undefined}>
		<Button variant="secondary" href="/settings/language">Coba lagi</Button>
	</EmptyState>
{:else}
	{#key s.version}
		<form method="POST" novalidate use:enhance={submitWith((b) => (busy = b))} class="narrow">
			<input type="hidden" name="version" value={s.version} />
			<FormSection title="Bahasa Default" cols={1}>
				<PgField
					label="Bahasa Default"
					name="default_language"
					kind="select"
					disabled={!data.canManage}
					options={s.supported.map((v) => ({ value: v, label: label(LANGUAGE_LABEL, v) }))}
					value={form?.values?.default_language ?? s.default_language}
					error={form?.errors?.default_language}
				/>
				<p class="info" role="status">Bahasa saat ini: <strong>{label(LANGUAGE_LABEL, s.default_language)}</strong></p>
				{#if data.canManage}<div><Button type="submit" {busy}>Simpan</Button></div>{/if}
			</FormSection>
		</form>
	{/key}
{/if}

<style>
	.narrow {
		max-width: 480px;
	}
	.info {
		margin: 0;
		padding: 12px 14px;
		border: var(--border-width) solid var(--color-info-border);
		border-radius: var(--radius-control);
		background: var(--color-info-bg);
		color: var(--color-info);
		font: 400 14px/20px var(--font-sans);
	}
</style>
