<script lang="ts">
	import { enhance } from '$app/forms';
	import Icon from '#lib/ui/Icon.svelte';
	import { isJobBusy, jobDownload, POLL_MAX_MS, POLL_MS } from './helpers';
	import { JOB_STATUS_LABEL, label } from './labels';
	import type { ExportFormat, Job } from './types';

	let {
		formats,
		hidden = {},
		formError = null,
		class: cls = ''
	}: {
		formats: ExportFormat[];
		/** Isian tetap yang ikut terkirim (mis. `dataset`). */
		hidden?: Record<string, string>;
		/** `exportError` dari hasil action (galat API apa adanya). */
		formError?: string | null;
		class?: string;
	} = $props();

	let busy = $state(false);
	let job = $state<Job | null>(null);
	let pollError = $state<string | null>(null);
	let localError = $state<string | null>(null);
	let run = 0;

	const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

	/** Polling /jobs/{id} tiap 2 detik; berhenti saat selesai/gagal/kedaluwarsa atau melewati batas waktu. */
	async function watch(first: Job) {
		const mine = ++run;
		job = first;
		pollError = null;
		const started = Date.now();
		let cur = first;
		while (mine === run && isJobBusy(cur.status) && Date.now() - started < POLL_MAX_MS) {
			await sleep(POLL_MS);
			if (mine !== run) return;
			try {
				const res = await fetch(`/jobs/${encodeURIComponent(cur.id)}`, { headers: { Accept: 'application/json' } });
				const j = (await res.json()) as { job?: Job; error?: string };
				if (!res.ok || !j.job) {
					pollError = j.error ?? 'Status ekspor tidak dapat dimuat.'; // TODO(design)
					return;
				}
				cur = j.job;
				job = cur;
			} catch {
				pollError = 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.';
				return;
			}
		}
		const url = jobDownload(cur);
		if (mine === run && url) window.location.href = url;
	}
</script>

<form
	method="POST"
	class="x {cls}"
	use:enhance={() => {
		busy = true;
		localError = null;
		return async ({ result, update }) => {
			if (result.type === 'redirect') window.location.href = result.location;
			else if (result.type === 'success' && result.data && 'exportJob' in result.data) void watch(result.data.exportJob as Job);
			else if (result.type === 'failure') localError = (result.data as { exportError?: string } | undefined)?.exportError ?? 'Ekspor gagal.'; // TODO(design)
			else await update({ reset: false });
			busy = false;
		};
	}}
>
	{#each Object.entries(hidden) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
	{#each formats as f (f.format + f.action)}
		<button type="submit" name="format" value={f.format} formaction={f.action} class="out" disabled={busy || (job !== null && isJobBusy(job.status))} aria-busy={busy}>{f.label}</button>
	{/each}
</form>

{#if job && (isJobBusy(job.status) || job.status === 'failed' || job.status === 'expired')}
	<p class="st" class:bad={job.status === 'failed' || job.status === 'expired'} role="status" aria-live="polite">
		{#if isJobBusy(job.status)}
			Ekspor {label(JOB_STATUS_LABEL, job.status).toLowerCase()}{job.progress_percent !== null ? ` · ${job.progress_percent}%` : ''}… Unduhan dimulai otomatis setelah selesai. <!-- TODO(design) -->
		{:else}
			<Icon name="circle-alert" size={16} /> {job.error?.message ?? `Ekspor ${label(JOB_STATUS_LABEL, job.status).toLowerCase()}.`}
		{/if}
	</p>
{/if}
{#if pollError || localError || formError}
	<p class="st bad" role="alert"><Icon name="circle-alert" size={16} /> {pollError ?? localError ?? formError}</p>
{/if}

<style>
	.x {
		display: contents;
	}
	.out {
		min-height: var(--size-control);
		padding: 0 14px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.out:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.st {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		flex-basis: 100%;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.st.bad {
		color: var(--color-danger);
	}
</style>
