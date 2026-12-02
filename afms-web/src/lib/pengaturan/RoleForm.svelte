<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from './enhance';
	import FormSection from './FormSection.svelte';
	import { HOME_VARIANT_LABEL } from './labels';
	import PgField from './PgField.svelte';
	import { bulkSet, collapseChecked, expandChecked, hasAll, type BulkMode } from './roles';
	import type { PermissionModule, Role } from './types';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';

	let {
		mode,
		role = null,
		catalog,
		form,
		canManage = true
	}: {
		mode: 'create' | 'edit';
		role?: Role | null;
		catalog: PermissionModule[];
		form?: { values?: Record<string, string>; errors?: Record<string, string> } | null;
		canManage?: boolean;
	} = $props();

	let busy = $state(false);
	const original = $derived(role?.permissions ?? []);
	const wildcardAll = $derived(hasAll(original));
	const editable = $derived(canManage && !wildcardAll);

	// svelte-ignore state_referenced_locally
	let checked = $state<Set<string>>(expandChecked(original, catalog));
	const submitted = $derived(wildcardAll ? ['*'] : collapseChecked(checked, original, catalog));

	const val = (name: string, fallback: string) => form?.values?.[name] ?? fallback;
	const err = (name: string) => form?.errors?.[name];

	function toggle(permission: string, on: boolean) {
		const next = new Set(checked);
		if (on) next.add(permission);
		else next.delete(permission);
		checked = next;
	}
	function bulk(m: BulkMode) {
		checked = bulkSet(m, checked, catalog);
	}
	const variants = Object.entries(HOME_VARIANT_LABEL).map(([value, label]) => ({ value, label }));
</script>

<form method="POST" novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
	{#if role}<input type="hidden" name="version" value={role.version ?? ''} />{/if}
	{#each submitted as p (p)}<input type="hidden" name="perm" value={p} />{/each}

	<fieldset disabled={!canManage || role?.code === 'super_admin'}>
		<FormSection title="Informasi Utama">
			<PgField label="Nama Role" name="name" required value={val('name', role?.name ?? '')} error={err('name')} />
			{#if mode === 'create'}
				<PgField label="Kode" name="code" value={val('code', '')} error={err('code')} hint="Huruf kecil dan garis bawah; kosong = dibuat dari nama." />
			{:else}
				<PgField label="Kode" name="_code" value={role?.code ?? ''} readonly hint="Kode tidak dapat diubah." />
			{/if}
			<div class="span"><PgField label="Deskripsi" name="description" kind="textarea" rows={2} value={val('description', role?.description ?? '')} error={err('description')} /></div>
			<PgField label="Tampilan beranda (mobile)" name="home_variant" kind="select" required options={[{ value: '', label: 'Pilih…' }, ...variants]} value={val('home_variant', role?.home_variant ?? '')} error={err('home_variant')} />
			<PgField label="Boleh mengelola di web" name="can_manage_on_web" kind="checkbox" checked={form?.values ? form.values.can_manage_on_web === 'on' : (role?.can_manage_on_web ?? false)} />
		</FormSection>
	</fieldset>

	<Card>
		<div class="head">
			<h2>Hak Akses</h2>
			{#if editable}
				<div class="bulk">
					<Button variant="secondary" onclick={() => bulk('all')}>Pilih semua</Button>
					<Button variant="secondary" onclick={() => bulk('view')}>Hanya lihat</Button>
					<Button variant="secondary" onclick={() => bulk('none')}>Kosongkan</Button>
				</div>
			{/if}
		</div>
		{#if wildcardAll}
			<p class="note" role="status">Role ini memiliki semua hak akses dan tidak dapat diubah.</p>
		{/if}
		{#if err('permissions')}<p class="e" role="alert">{err('permissions')}</p>{/if}
		<table class="matrix">
			<thead>
				<tr><th scope="col">Modul</th><th scope="col">Aksi</th></tr>
			</thead>
			<tbody>
				{#each catalog as m (m.module)}
					<tr>
						<th scope="row">{m.label}</th>
						<td>
							<div class="acts">
								{#each m.actions as a (a.permission)}
									<label class="cb" class:locked={!a.grantable && !wildcardAll}>
										<input
											type="checkbox"
											checked={wildcardAll || checked.has(a.permission)}
											disabled={!editable || !a.grantable}
											onchange={(e) => toggle(a.permission, (e.currentTarget as HTMLInputElement).checked)}
										/>
										<span>{a.label}</span>
									</label>
								{/each}
							</div>
						</td>
					</tr>
				{/each}
			</tbody>
		</table>
		{#if editable && catalog.some((m) => m.actions.some((a) => !a.grantable))}
			<p class="note">Izin yang tidak Anda miliki tidak dapat diberikan ke role lain.</p>
		{/if}
	</Card>

	<div class="foot">
		{#if editable}<Button type="submit" {busy}>Simpan</Button>{/if}
		<Button variant="secondary" href="/settings/roles">Batal</Button>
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
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 12px;
		margin-bottom: 12px;
	}
	h2 {
		margin: 0;
		font: 700 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.bulk {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	.matrix {
		width: 100%;
		border-collapse: collapse;
	}
	.matrix th,
	.matrix td {
		padding: 8px 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		text-align: left;
		vertical-align: top;
	}
	.matrix thead th {
		background: var(--color-bg);
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.matrix tbody th {
		width: 30%;
		font-weight: 500;
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 20px;
	}
	.cb {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 36px;
		cursor: pointer;
	}
	.cb.locked {
		color: var(--color-text-secondary);
		cursor: not-allowed;
	}
	.cb input {
		width: 20px;
		height: 20px;
		accent-color: var(--color-brand-600);
	}
	.note {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.e {
		margin: 0 0 8px;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
	.foot {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	@media (max-width: 720px) {
		.matrix tbody th {
			width: auto;
		}
		.matrix tr {
			display: grid;
		}
	}
</style>
