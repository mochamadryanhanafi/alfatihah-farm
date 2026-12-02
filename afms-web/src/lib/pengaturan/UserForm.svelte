<script lang="ts">
	import { enhance } from '$app/forms';
	import { submitWith } from './enhance';
	import FormSection from './FormSection.svelte';
	import { LANGUAGE_LABEL } from './labels';
	import PgField from './PgField.svelte';
	import type { User } from './types';
	import Button from '#lib/ui/Button.svelte';

	let {
		mode,
		user = null,
		farms,
		roles,
		rolesNote = null,
		form,
		action
	}: {
		mode: 'create' | 'edit';
		user?: User | null;
		farms: { id: string; name: string }[];
		roles: { id: string; name: string }[];
		rolesNote?: string | null;
		form?: { values?: Record<string, string>; errors?: Record<string, string> } | null;
		action?: string;
	} = $props();

	let busy = $state(false);
	const val = (name: string, fallback: string) => form?.values?.[name] ?? fallback;
	const err = (name: string) => form?.errors?.[name];
	const checked = (name: string, fallback: boolean) => (form?.values ? form.values[name] === 'on' : fallback);
	const roleOf = (farmId: string) => user?.memberships.find((m) => m.farm.id === farmId)?.role.id ?? '';
</script>

<form method="POST" {action} novalidate use:enhance={submitWith((b) => (busy = b))} class="stack">
	{#if user}<input type="hidden" name="version" value={user.version ?? ''} />{/if}
	<FormSection title="Informasi Utama">
		<PgField label="Nama" name="name" required autocomplete="off" value={val('name', user?.name ?? '')} error={err('name')} />
		<PgField label="Email" name="email" kind="email" required inputmode="email" autocomplete="off" value={val('email', user?.email ?? '')} error={err('email')} />
		<PgField label="No. HP" name="phone" kind="tel" inputmode="tel" autocomplete="off" value={val('phone', user?.phone ?? '')} error={err('phone')} />
		<PgField
			label="Bahasa"
			name="language"
			kind="select"
			options={Object.entries(LANGUAGE_LABEL).map(([value, label]) => ({ value, label }))}
			value={val('language', user?.language ?? 'id')}
		/>
		{#each farms as f (f.id)}
			<PgField
				label={farms.length > 1 ? `Role — ${f.name}` : 'Role'}
				name={`role.${f.id}`}
				kind="select"
				options={[{ value: '', label: farms.length > 1 ? 'Tanpa akses ke farm ini' : 'Pilih role…' }, ...roles.map((r) => ({ value: r.id, label: r.name }))]}
				value={val(`role.${f.id}`, roleOf(f.id))}
			/>
		{/each}
		{#if farms.length === 1}
			<PgField label="Farm" name="_farm" value={farms[0].name} readonly />
		{/if}
		{#if err('memberships')}<p class="e span" role="alert">{err('memberships')}</p>{/if}
		{#if rolesNote}<p class="note span" role="status">Daftar role tidak dapat dimuat: {rolesNote}</p>{/if}
		<PgField label="Akun aktif" name="is_active" kind="checkbox" checked={checked('is_active', user?.is_active ?? true)} />
	</FormSection>

	{#if mode === 'create'}
		<FormSection title="Password">
			<PgField label="Password" name="password" kind="password" autocomplete="new-password" error={err('password')} />
			<PgField label="Ulangi Password" name="password_confirmation" kind="password" autocomplete="new-password" error={err('password_confirmation')} />
			<div class="span">
				<PgField label="Kirim undangan atur kata sandi (bila password dikosongkan)" name="send_invitation" kind="checkbox" checked={checked('send_invitation', true)} />
			</div>
		</FormSection>
	{/if}

	<div class="foot">
		<Button type="submit" {busy}>Simpan</Button>
		<Button variant="secondary" href="/settings/users">Batal</Button>
	</div>
</form>

<style>
	.stack {
		display: grid;
		gap: 20px;
	}
	.foot {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	.e {
		margin: 0;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
	.note {
		margin: 0;
		color: var(--color-text-secondary);
		font: 400 13px/18px var(--font-sans);
	}
</style>
