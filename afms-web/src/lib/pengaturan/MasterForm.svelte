<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from './enhance';
	import FormSection from './FormSection.svelte';
	import { ENUM_VALUE_LABEL, FIELD_HINT, inputValue } from './master';
	import PgField from './PgField.svelte';
	import type { Dataset, DatasetRecord } from './types';
	import Button from '#lib/ui/Button.svelte';

	let {
		dataset,
		record = null,
		form,
		refOptions = {},
		canWrite = true
	}: {
		dataset: Dataset;
		record?: DatasetRecord | null;
		form?: { values?: Record<string, string>; errors?: Record<string, string> } | null;
		refOptions?: Record<string, { value: string; label: string }[]>;
		canWrite?: boolean;
	} = $props();

	let busy = $state(false);
	const editable = $derived(dataset.fields.filter((f) => !f.read_only));
	const val = (name: string, fallback: string) => form?.values?.[name] ?? fallback;
	const err = (name: string) => form?.errors?.[name];
	const checked = (name: string, fallback: boolean) => (form?.values ? form.values[name] === 'on' : fallback);
	const isNew = $derived(!record);
	const suffixOf = (t: string) => (t === 'gram' ? 'kg' : t === 'money' ? 'Rp' : t === 'percent' ? '%' : undefined);
</script>

<form method="POST" novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
	{#if record}<input type="hidden" name="version" value={record.version ?? ''} />{/if}
	<fieldset disabled={!canWrite}>
		<FormSection title="Informasi Utama">
			<PgField label="Kode" name="code" value={val('code', record?.code ?? '')} error={err('code')} hint="Boleh dikosongkan untuk kode otomatis." />
			<PgField label="Nama" name="name" required value={val('name', record?.name ?? '')} error={err('name')} />
			{#each editable as f (f.key)}
				{#if f.type === 'boolean'}
					<PgField label={f.label} name={f.key} kind="checkbox" checked={checked(f.key, Boolean(record?.[f.key]))} error={err(f.key)} />
				{:else if f.type === 'text'}
					<div class="span"><PgField label={f.label} name={f.key} kind="textarea" required={f.required} value={val(f.key, inputValue(f, record))} error={err(f.key)} /></div>
				{:else if f.type === 'enum'}
					<PgField
						label={f.label}
						name={f.key}
						kind="select"
						required={f.required}
						value={val(f.key, inputValue(f, record))}
						options={[{ value: '', label: 'Pilih…' }, ...(f.enum ?? []).map((o) => ({ value: o, label: ENUM_VALUE_LABEL[o] ?? o }))]}
						error={err(f.key)}
					/>
				{:else if f.type === 'ref'}
					<PgField
						label={f.label}
						name={f.key}
						kind="select"
						required={f.required}
						value={val(f.key, inputValue(f, record))}
						options={[{ value: '', label: 'Pilih…' }, ...(refOptions[f.key] ?? [])]}
						error={err(f.key)}
					/>
				{:else if f.type === 'date' || f.type === 'time'}
					<PgField label={f.label} name={f.key} kind={f.type} required={f.required} value={val(f.key, inputValue(f, record))} error={err(f.key)} />
				{:else}
					<PgField
						label={f.label}
						name={f.key}
						required={f.required}
						inputmode={f.type === 'string' ? undefined : 'decimal'}
						suffix={suffixOf(f.type)}
						hint={FIELD_HINT[`${dataset.key}.${f.key}`]}
						value={val(f.key, inputValue(f, record))}
						error={err(f.key)}
					/>
				{/if}
			{/each}
			<PgField label="Aktif" name="is_active" kind="checkbox" checked={checked('is_active', record?.is_active ?? true)} />
		</FormSection>
	</fieldset>
	<div class="foot">
		{#if canWrite}<Button type="submit" {busy}>Simpan</Button>{/if}
		<Button variant="secondary" href={`/settings/master/${dataset.key}`}>Batal</Button>
	</div>
</form>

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
	.foot {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
