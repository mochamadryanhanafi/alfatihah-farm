<script lang="ts">
	import { enhance } from '$app/forms';
	import { navigating } from '$app/state';
	import { dateTime } from '#lib/format/index';
	import { label, NOTIFICATION_TYPE_LABEL, notificationHref, SEVERITY_NAME, SEVERITY_TONE } from '#lib/umum/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';

	let { data, form } = $props();

	const loading = $derived(Boolean(navigating.to));
	let busy = $state(false);

	const submit = () => {
		busy = true;
		return async ({ update }: { update: (o?: { reset?: boolean }) => Promise<void> }) => {
			await update({ reset: false });
			busy = false;
		};
	};
</script>

<PageHeader title="Notifikasi" subtitle="Peringatan operasional: kandang penuh, ternak sakit, kematian, selisih, invoice jatuh tempo, hampir expired, dll.">
	{#snippet actions()}
		<form method="POST" action="?/readAll" use:enhance={submit}>
			<button type="submit" class="all" disabled={busy || data.unread === 0 || data.sample}>Tandai Semua Dibaca</button>
		</form>
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint notifikasi belum tersedia di API, jadi daftar di bawah bukan data sebenarnya dan status baca tidak dapat diubah.</span>
	</p>
{/if}
{#if form?.message}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{form.message}</span>
	</p>
{:else if form?.ok}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>{form.ok}</span>
	</p>
{/if}

<div class="seg" role="group" aria-label="Saring notifikasi">
	<a href="/notifications" class:on={data.filter === 'all'} aria-current={data.filter === 'all' ? 'true' : undefined}>Semua</a>
	<a href="/notifications?filter=unread" class:on={data.filter === 'unread'} aria-current={data.filter === 'unread' ? 'true' : undefined}>Belum dibaca · {data.unread}</a>
</div>

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Notifikasi tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href="/notifications{data.filter === 'unread' ? '?filter=unread' : ''}">Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if data.items.length === 0}
		<Card pad={false}>
			{#if data.filter === 'unread'}
				<EmptyState icon="bell" title="Semua sudah dibaca" description="Tidak ada notifikasi yang belum dibaca.">
					<a class="retry" href="/notifications">Lihat semua notifikasi</a>
				</EmptyState>
			{:else}
				<EmptyState icon="bell" title="Belum ada notifikasi" description="Peringatan operasional akan muncul di sini." />
			{/if}
		</Card>
	{:else}
		<ul class="list">
			{#each data.items as n (n.id)}
				{@const href = notificationHref(n.target)}
				{@const tone = SEVERITY_TONE[n.severity] ?? 'info'}
				<li class="item" class:read={n.is_read}>
					<span class="dot {tone}" title={label(SEVERITY_NAME, n.severity)}>
						<Icon name="bell" size={20} label={label(SEVERITY_NAME, n.severity)} />
					</span>
					<div class="main">
						<div class="title">
							<strong>{n.title}</strong>
							<Badge>{label(NOTIFICATION_TYPE_LABEL, n.type)}</Badge>
							{#if !n.is_read}<span class="new">Baru</span>{/if}
						</div>
						<p class="msg">{n.message}</p>
						<time datetime={n.created_at}>{dateTime(n.created_at)}</time>
					</div>
					<div class="acts">
						{#if href}
							{#if n.is_read}
								<a class="btn" {href}>Buka</a>
							{:else}
								<form method="POST" action="?/open">
									<input type="hidden" name="id" value={n.id} />
									<input type="hidden" name="href" value={href} />
									<button type="submit" class="btn" disabled={busy}>Buka</button>
								</form>
							{/if}
						{/if}
						{#if !n.is_read}
							<form method="POST" action="?/read" use:enhance={submit}>
								<input type="hidden" name="id" value={n.id} />
								<button type="submit" class="btn" disabled={busy || data.sample}>Tandai dibaca</button>
							</form>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
		<Pagination shown={data.items.length} total={data.total} hasMore={data.hasMore} nextHref={data.next ?? undefined} firstHref={data.first ?? undefined} />
	{/if}
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.all,
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.all:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.seg {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		width: fit-content;
		max-width: 100%;
		margin-bottom: 16px;
		padding: 4px;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.seg a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.seg a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.list {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.item {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		align-items: flex-start;
		padding: 14px 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
	}
	.item.read {
		opacity: 0.65;
	}
	.dot {
		flex: none;
		display: grid;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: 50%;
	}
	.dot.danger {
		background: var(--color-danger-bg);
		color: var(--color-danger);
	}
	.dot.warning {
		background: var(--color-warning-bg);
		color: var(--color-warning);
	}
	.dot.info {
		background: var(--color-info-bg);
		color: var(--color-info);
	}
	.main {
		flex: 1 1 280px;
		display: grid;
		gap: 4px;
		min-width: 0;
	}
	.title {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}
	.title strong {
		font: 600 15px/20px var(--font-sans);
	}
	.new {
		font: 700 12px/16px var(--font-sans);
		color: var(--color-brand-700);
	}
	.msg {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	time {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: center;
	}
	.acts form {
		display: contents;
	}
	.btn {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 12px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-brand-700);
		font: 600 13px/18px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>
