<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { LookupOpt } from './forms';

	// Pemilih berbasis GET /v1/lookups/{name} (lewat BFF /animals/lookup/{name}): pencarian (debounce 300 ms) + "Muat lebih banyak" (kursor).
	// Nilai terkirim lewat input tersembunyi `name` (+ `name__label` agar form bisa dipulihkan setelah galat).
	//  - valueKey='id'   : nilai = id butir; mengetik lagi mengosongkan pilihan.
	//  - valueKey='label': nilai = label (mis. eartag). `free` → teks ketikan ikut terkirim walau tak ada di daftar (server yang menolak).
	//  - multiple        : daftar pilihan (chip); nilai = banyak input tersembunyi `name`.
	let {
		name,
		lookup,
		params = {},
		value = '',
		text = '',
		values = [],
		valueKey = 'id',
		free = false,
		multiple = false,
		placeholder = 'Cari…',
		id,
		describedby,
		invalid,
		disabled = false,
		maxlength,
		filter,
		onselect
	}: {
		name: string;
		lookup: string;
		params?: Record<string, string>;
		/** Nilai awal (id, atau label bila valueKey='label'). */
		value?: string;
		/** Teks tampil awal untuk `value` (label butir). */
		text?: string;
		/** Nilai awal untuk `multiple`. */
		values?: string[];
		valueKey?: 'id' | 'label';
		free?: boolean;
		multiple?: boolean;
		placeholder?: string;
		id?: string;
		describedby?: string;
		invalid?: 'true';
		disabled?: boolean;
		/** Saring butir di klien (mis. hanya blok karantina). */
		filter?: (o: LookupOpt) => boolean;
		onselect?: (o: LookupOpt | null) => void;
		/** Batas panjang teks ketikan (mode `free`). */
		maxlength?: number;
	} = $props();

	const uid = $props.id();
	const listId = `${uid}-list`;

	// svelte-ignore state_referenced_locally
	let picked = $state<{ value: string; label: string } | null>(value ? { value, label: text || value } : null);
	// svelte-ignore state_referenced_locally
	let query = $state(valueKey === 'label' ? value : text);
	// svelte-ignore state_referenced_locally
	let chips = $state<string[]>([...values]);
	let open = $state(false);
	let items = $state<LookupOpt[]>([]);
	let next = $state<string | null>(null);
	let loading = $state(false);
	let err = $state('');
	let active = $state(-1);
	let loaded = $state(false);
	let seq = 0;
	let timer: ReturnType<typeof setTimeout> | undefined;
	let root: HTMLDivElement | undefined;

	const optValue = (o: LookupOpt): string => (valueKey === 'label' ? o.label : o.id);
	const shown = $derived(items.filter((o) => !multiple || !chips.includes(optValue(o))));
	const hidden = $derived(multiple ? '' : valueKey === 'label' ? (free ? query : (picked?.value ?? '')) : (picked?.value ?? ''));

	async function fetchItems(q: string, cursor: string | null, append: boolean) {
		const my = ++seq;
		loading = true;
		err = '';
		const u = new URLSearchParams({ ...params, limit: '20' });
		if (q) u.set('q', q);
		if (cursor) u.set('cursor', cursor);
		try {
			const res = await fetch(`/animals/lookup/${lookup}?${u}`, { headers: { Accept: 'application/json' } });
			const j = (await res.json()) as { items?: LookupOpt[]; next_cursor?: string | null; error?: string };
			if (my !== seq) return;
			if (!res.ok) {
				err = j.error ?? 'Pilihan tidak dapat dimuat.'; // TODO(design)
				if (!append) items = [];
				return;
			}
			const got = (j.items ?? []).filter(filter ?? (() => true));
			items = append ? [...items, ...got] : got;
			next = j.next_cursor ?? null;
			loaded = true;
			active = -1;
		} catch {
			if (my === seq) err = 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.';
		} finally {
			if (my === seq) loading = false;
		}
	}

	function schedule() {
		clearTimeout(timer);
		timer = setTimeout(() => void fetchItems(query.trim(), null, false), 300);
	}

	function choose(o: LookupOpt) {
		if (o.disabled) return;
		if (multiple) {
			if (!chips.includes(o.label)) chips = [...chips, o.label];
			query = '';
			onselect?.(o);
			void fetchItems('', null, false);
			return;
		}
		picked = { value: optValue(o), label: o.label };
		query = o.label;
		open = false;
		onselect?.(o);
	}

	function addFree() {
		const t = query.trim().toUpperCase();
		if (multiple && free && t && !chips.includes(t)) chips = [...chips, t];
		query = '';
	}

	function oninput() {
		if (!multiple && valueKey === 'id' && picked) {
			picked = null;
			onselect?.(null);
		}
		if (!multiple && valueKey === 'label') picked = null;
		open = true;
		schedule();
	}

	function onfocus() {
		open = true;
		if (!loaded) void fetchItems(query.trim(), null, false);
	}

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') {
			e.preventDefault();
			open = true;
			active = Math.min(active + 1, shown.length - 1);
		} else if (e.key === 'ArrowUp') {
			e.preventDefault();
			active = Math.max(active - 1, 0);
		} else if (e.key === 'Enter') {
			if (open && active >= 0 && shown[active]) {
				e.preventDefault();
				choose(shown[active]);
			} else if (multiple && free && query.trim()) {
				e.preventDefault();
				addFree();
			}
		} else if (e.key === 'Escape') {
			open = false;
		} else if (e.key === 'Backspace' && multiple && !query && chips.length) {
			chips = chips.slice(0, -1);
		}
	}

	function onfocusout(e: FocusEvent) {
		if (root && e.relatedTarget instanceof Node && root.contains(e.relatedTarget)) return;
		open = false;
		// Teks ketikan bebas pada multi-pilih dijadikan chip saat fokus keluar agar tidak hilang diam-diam.
		if (multiple && free && query.trim()) addFree();
	}
</script>

<div class="lp" bind:this={root} onfocusout={onfocusout}>
	{#if multiple}
		{#each chips as c (c)}<input type="hidden" {name} value={c} />{/each}
		{#if chips.length}
			<ul class="chips" aria-label="Terpilih">
				{#each chips as c (c)}
					<li>
						{c}
						<button type="button" class="x" aria-label="Hapus {c}" {disabled} onclick={() => (chips = chips.filter((x) => x !== c))}><Icon name="x" size={14} /></button>
					</li>
				{/each}
			</ul>
		{/if}
	{:else}
		<input type="hidden" {name} value={hidden} />
		<input type="hidden" name="{name}__label" value={picked?.label ?? ''} />
	{/if}
	<input
		{id}
		type="text"
		role="combobox"
		autocomplete="off"
		aria-autocomplete="list"
		aria-expanded={open}
		aria-controls={listId}
		aria-activedescendant={active >= 0 ? `${uid}-o${active}` : undefined}
		aria-invalid={invalid}
		aria-describedby={describedby}
		{placeholder}
		{maxlength}
		{disabled}
		bind:value={query}
		{oninput}
		{onfocus}
		{onkeydown}
	/>
	{#if open}
		<div class="pop">
			<ul id={listId} role="listbox" aria-label={placeholder}>
				{#each shown as o, i (o.id)}
					<li id="{uid}-o{i}" role="option" aria-selected={!multiple && picked?.value === optValue(o)} aria-disabled={o.disabled || undefined} class:act={i === active} class:dis={o.disabled}>
						<!-- Pakai tombol agar bisa difokus/diketuk; mousedown dicegah supaya fokus input tidak hilang sebelum klik. -->
						<button type="button" tabindex="-1" disabled={o.disabled} onmousedown={(e) => e.preventDefault()} onclick={() => choose(o)}>
							<span class="l">{o.label}</span>
							{#if o.sublabel}<span class="s">{o.sublabel}</span>{/if}
						</button>
					</li>
				{/each}
			</ul>
			<p class="st" role="status" aria-live="polite">
				{#if loading}Memuat…
				{:else if err}{err}
				{:else if shown.length === 0}{query.trim() ? 'Tidak ada pilihan yang cocok. Ubah kata pencarian.' : 'Belum ada data.'}
				{/if}
			</p>
			{#if next && !loading}
				<button type="button" class="more" onmousedown={(e) => e.preventDefault()} onclick={() => void fetchItems(query.trim(), next, true)}>Muat lebih banyak</button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.lp {
		position: relative;
		display: grid;
		gap: 6px;
		min-width: 0;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.chips li {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 4px 2px 10px;
		border: var(--border-width) solid var(--color-border);
		border-radius: 999px;
		background: var(--color-surface-muted);
		font: 500 13px/20px var(--font-sans);
	}
	.x {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		border: 0;
		border-radius: 999px;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.pop {
		position: absolute;
		z-index: 20;
		top: 100%;
		left: 0;
		right: 0;
		margin-top: 4px;
		max-height: 280px;
		overflow: auto;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		box-shadow: var(--shadow-card);
	}
	ul[role='listbox'] {
		margin: 0;
		padding: 4px;
		list-style: none;
	}
	li[role='option'] button {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		width: 100%;
		min-height: 44px;
		padding: 6px 10px;
		border: 0;
		border-radius: 6px;
		background: transparent;
		text-align: left;
		cursor: pointer;
		font: inherit;
		color: var(--color-text);
	}
	li.act button,
	li[role='option'] button:hover {
		background: var(--color-brand-100);
	}
	li.dis button {
		opacity: 0.5;
		cursor: not-allowed;
	}
	.l {
		font: 500 14px/20px var(--font-sans);
	}
	.s {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.st {
		margin: 0;
		padding: 6px 12px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.st:empty {
		display: none;
	}
	.more {
		width: 100%;
		min-height: 44px;
		border: 0;
		border-top: var(--border-width) solid var(--color-border);
		background: transparent;
		color: var(--color-brand-700);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
</style>
