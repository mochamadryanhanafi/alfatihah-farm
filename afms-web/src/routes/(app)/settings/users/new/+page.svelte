<script lang="ts">
	import Notices from '#lib/pengaturan/Notices.svelte';
	import UserForm from '#lib/pengaturan/UserForm.svelte';
	import SetupLink from '#lib/pengaturan/SetupLink.svelte';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const failed = $derived(form && 'errors' in form ? form : null);
</script>

<a class="back" href="/settings/users">← Kembali</a>
<PageHeader title="Tambah User" subtitle="Isi password, atau kirim undangan agar pengguna mengatur kata sandinya sendiri." />
{#if form && 'created' in form && form.setupUrl}
	<Notices success="User dibuat." />
	<SetupLink url={form.setupUrl} failed={form.setupFailed} />
	<Button variant="secondary" href="/settings/users/{form.created}">Buka User</Button>
{:else}
<Notices sample={data.sample} formError={failed?.formError} sampleText="Data asli user belum ada, jadi akun tidak dapat disimpan." />
<UserForm mode="create" farms={data.farms} roles={data.roles} rolesNote={data.rolesNote} form={failed} />
{/if}

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
</style>
