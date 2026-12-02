<script lang="ts">
	import Notices from '#lib/pengaturan/Notices.svelte';
	import UserForm from '#lib/pengaturan/UserForm.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
</script>

<a class="back" href="/settings/users">← Kembali</a>
<PageHeader title="Tambah User" subtitle="Isi password, atau kirim undangan agar pengguna mengatur kata sandinya sendiri." />
<Notices sample={data.sample} formError={form?.formError} sampleText="Endpoint user belum tersedia di API, jadi akun tidak dapat disimpan." />
<UserForm mode="create" farms={data.farms} roles={data.roles} rolesNote={data.rolesNote} {form} />

<style>
	.back {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		margin-bottom: 4px;
		font: 500 14px/20px var(--font-sans);
	}
</style>
