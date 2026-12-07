<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { can } from '#lib/auth/can';
	import { date, dateTime, rupiah, weight } from '#lib/format/index';
	import {
		CLAIM_KIND_LABEL,
		CLAIM_STATUS_LABEL,
		claimStatusTone,
		CONTRACT_STATUS_LABEL,
		contractStatusTone,
		label,
		PARTNER_SCHEME_LABEL,
		PARTNER_STATUS_LABEL,
		partnerStatusTone,
		PAY_METHOD_LABEL,
		SETTLEMENT_LINE_LABEL,
		SETTLEMENT_STATUS_LABEL,
		settlementStatusTone
	} from '#lib/keuangan/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import ClaimFields from '#lib/keuangan/ui/ClaimFields.svelte';
	import ContractFields from '#lib/keuangan/ui/ContractFields.svelte';
	import Field from '#lib/keuangan/ui/Field.svelte';
	import FormDialog from '#lib/keuangan/ui/FormDialog.svelte';
	import SettlementFields from '#lib/keuangan/ui/SettlementFields.svelte';
	import type { SettlementPreview } from '#lib/keuangan/types';
	import '#lib/keuangan/ui/form.css';

	let { data, form } = $props();
	const loading = $derived(Boolean(navigating.to));
	const p = $derived(data.partner);
	const pos = $derived(p.position);
	const canLivestock = $derived(can(data.permissions, 'livestock.view'));
	const activeContract = $derived(data.contracts?.rows.find((c) => c.status === 'active'));
	const retryHref = $derived(appPage.url.pathname + appPage.url.search);

	const tabHref = (key: string) => (key === 'ringkasan' ? `/partners/${p.id}` : `/partners/${p.id}?tab=${key}`);
	const ratio = (r: { first: number; second: number } | null) => (r ? `${r.first} : ${r.second}` : '—');

	const contractCols = $derived<Column[]>([
		{ key: 'number', label: 'Nomor', min: '130px' },
		{ key: 'scheme', label: 'Skema' },
		{ key: 'ratio', label: 'Rasio' },
		{ key: 'period', label: 'Periode', min: '190px' },
		{ key: 'livestock', label: 'Ternak', min: '150px' },
		{ key: 'pens', label: 'Kandang' },
		{ key: 'status', label: 'Status' },
		...(data.canManage ? [{ key: 'actions', label: 'Aksi' }] : [])
	]);
	const livestockCols: Column[] = [
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'entry', label: 'Masuk' },
		{ key: 'weight', label: 'Bobot Terakhir', align: 'right' }
	];
	const ledgerCols: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'desc', label: 'Keterangan', min: '200px' },
		{ key: 'amount', label: 'Mutasi', align: 'right', min: '140px' },
		{ key: 'balance', label: 'Saldo', align: 'right', min: '140px' }
	];
	const claimCols = $derived<Column[]>([
		{ key: 'number', label: 'Nomor', min: '130px' },
		{ key: 'date', label: 'Tanggal' },
		{ key: 'kind', label: 'Jenis' },
		{ key: 'desc', label: 'Keterangan', min: '200px' },
		...(data.claims?.rows.some((c) => c.amount !== undefined) ? [{ key: 'amount', label: 'Nominal', align: 'right' as const, min: '130px' }] : []),
		{ key: 'status', label: 'Status' },
		...(data.canClaimWrite || data.canSettle ? [{ key: 'actions', label: 'Aksi' }] : [])
	]);
	const settlementCols = $derived<Column[]>([
		{ key: 'number', label: 'Nomor', min: '150px' },
		{ key: 'contract', label: 'Kontrak' },
		{ key: 'period', label: 'Periode', min: '190px' },
		{ key: 'net', label: 'Bersih', align: 'right', min: '130px' },
		{ key: 'paid', label: 'Dibayar', align: 'right', min: '130px' },
		{ key: 'outstanding', label: 'Sisa', align: 'right', min: '130px' },
		{ key: 'status', label: 'Status' },
		...(data.canSettle ? [{ key: 'actions', label: 'Aksi' }] : [])
	]);
</script>

<PageHeader title={p.name} subtitle="Profil mitra">
	{#snippet actions()}
		<Button variant="secondary" href="/partners">Kembali</Button>
		{#if data.canManage}<Button href="/partners/{p.id}/edit">Ubah Mitra</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.flash === 'created'}
	<!-- TODO(design): teks sukses tambah/ubah mitra belum ada di dokumen -->
	<p class="banner kf-notice" role="status">Mitra {p.name} berhasil ditambahkan.</p>
{:else if data.flash === 'updated'}
	<p class="banner kf-notice" role="status">Mitra {p.name} berhasil diperbarui.</p>
{/if}
{#if form?.notice}
	<p class="banner kf-notice" role="status">{form.notice}</p>
{/if}

<div class="badges">
	<Badge tone={partnerStatusTone(p.status)}>{label(PARTNER_STATUS_LABEL, p.status)}</Badge>
	<Badge>{label(PARTNER_SCHEME_LABEL, p.scheme)}</Badge>
</div>

{#if data.sample || data.tabSample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Data contoh: endpoint mitra belum diimplementasikan di API, isi di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<nav class="tabs" aria-label="Profil mitra">
	{#each data.tabs as t (t.key)}
		<a href={tabHref(t.key)} class:on={data.tab === t.key} aria-current={data.tab === t.key ? 'page' : undefined}>{t.label}</a>
	{/each}
</nav>

<div class="page" class:loading aria-busy={loading}>
	{#if data.tab === 'ringkasan'}
		{#if pos}
			<div class="grid4">
				<StatCard label="Ternak di Stok" value="{pos.in_stock_count.toLocaleString('id-ID')} ekor" sub={p.pen_names.length ? p.pen_names.join(', ') : 'Tanpa ternak aktif'} />
				<StatCard label="Mati" value="{pos.dead_count.toLocaleString('id-ID')} ekor" tone={pos.dead_count > 0 ? 'warning' : 'neutral'} />
				<StatCard label="Total Bobot" value={weight(pos.total_weight_g)} />
				{#if pos.liability_amount !== undefined}
					<StatCard label="Saldo Kewajiban" value={rupiah(pos.liability_amount)} tone="warning" />
				{/if}
			</div>
		{/if}
		<div class="two">
			<Card>
				<h3>Profil Mitra</h3>
				<dl>
					<dt>Nama</dt>
					<dd>{p.name}</dd>
					<dt>PIC</dt>
					<dd>{p.pic_name ?? '—'}</dd>
					<dt>Skema</dt>
					<dd>{label(PARTNER_SCHEME_LABEL, p.scheme)}</dd>
					<dt>Status</dt>
					<dd>{label(PARTNER_STATUS_LABEL, p.status)}</dd>
					<dt>Ternak aktif</dt>
					<dd>{p.active_livestock_count === 0 ? 'Tanpa ternak aktif' : `${p.active_livestock_count.toLocaleString('id-ID')} ekor`}</dd>
					<dt>Kandang</dt>
					<dd>{p.pen_names.length ? p.pen_names.join(', ') : '—'}</dd>
					{#if p.code}<dt>Kode</dt><dd>{p.code}</dd>{/if}
					{#if p.phone}<dt>Telepon</dt><dd>{p.phone}</dd>{/if}
					{#if p.email}<dt>Email</dt><dd>{p.email}</dd>{/if}
					{#if p.address}<dt>Alamat</dt><dd>{p.address}</dd>{/if}
					{#if p.notes}<dt>Catatan</dt><dd>{p.notes}</dd>{/if}
					{#if p.bank_account}<dt>Rekening</dt><dd>{p.bank_account.bank_name} · {p.bank_account.account_number} · a.n. {p.bank_account.account_holder}</dd>{/if}
				</dl>
			</Card>
			<Card>
				<h3>Skema & Kontrak Aktif</h3>
				{#if data.contracts?.error}
					<p class="muted">{data.contracts.error}</p>
				{:else if activeContract}
					<dl>
						<dt>Skema</dt>
						<dd>{label(PARTNER_SCHEME_LABEL, activeContract.scheme)}</dd>
						<dt>Kontrak</dt>
						<dd>{activeContract.number}</dd>
						<dt>Rasio bagi hasil</dt>
						<dd>{ratio(activeContract.share_ratio)}</dd>
						<dt>Periode</dt>
						<dd>{date(activeContract.start_date)} – {date(activeContract.end_date)}</dd>
						<dt>Ternak kontrak</dt>
						<dd>{activeContract.livestock_count.toLocaleString('id-ID')} ekor</dd>
					</dl>
					<p class="muted"><a href={tabHref('kontrak')}>Lihat semua kontrak</a></p>
				{:else}
					<p class="muted">Tidak ada kontrak aktif.</p>
				{/if}
			</Card>
		</div>
	{:else if data.tab === 'kontrak'}
		{#if data.canManage}
			<div class="bar">
				<FormDialog title="Tambah Kontrak" action="?/createContract" confirmLabel="Simpan Kontrak" trigger={{ label: 'Tambah Kontrak' }}>
					{#snippet children({ errors })}
						<ContractFields {errors} scheme={p.scheme} livestock={data.livestockOpts} />
					{/snippet}
				</FormDialog>
			</div>
		{/if}
		{#if data.contracts?.error}
			<Card pad={false}><EmptyState icon="circle-alert" title="Kontrak tidak dapat dimuat" description={data.contracts.error}><a class="retry" href={retryHref}>Coba lagi</a></EmptyState></Card>
		{:else if data.contracts && data.contracts.rows.length === 0}
			<Card pad={false}><EmptyState icon="handshake" title="Belum ada kontrak" description="Kontrak mitra ini akan tampil di sini." /></Card>
		{:else if data.contracts}
			<Card pad={false}>
				<DataTable columns={contractCols} rows={data.contracts.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'number'}
							{r.number}
						{:else if c.key === 'scheme'}
							{label(PARTNER_SCHEME_LABEL, r.scheme)}
						{:else if c.key === 'ratio'}
							{ratio(r.share_ratio)}
						{:else if c.key === 'period'}
							{date(r.start_date)} – {date(r.end_date)}
						{:else if c.key === 'livestock'}
							{#if r.active_livestock_count === 0 && r.livestock_count > 0}
								{r.livestock_count.toLocaleString('id-ID')} ekor <span class="sub">(semua sudah keluar)</span>
							{:else}
								{r.active_livestock_count.toLocaleString('id-ID')} dari {r.livestock_count.toLocaleString('id-ID')} ekor
							{/if}
						{:else if c.key === 'pens'}
							{r.pen_names.length ? r.pen_names.join(', ') : '—'}
						{:else if c.key === 'status'}
							<Badge tone={contractStatusTone(r.status)}>{label(CONTRACT_STATUS_LABEL, r.status)}</Badge>
						{:else if c.key === 'actions'}
							{#if r.status === 'active'}
								<span class="kf-rowacts">
									<FormDialog title="Ubah Kontrak {r.number}" action="?/updateContract" confirmLabel="Simpan Perubahan" hidden={{ contract_id: r.id, version: String(r.version ?? ''), orig_end_date: r.end_date, orig_note: r.note ?? '', orig_ratio_first: String(r.share_ratio?.first ?? ''), orig_ratio_second: String(r.share_ratio?.second ?? '') }} trigger={{ label: 'Ubah', link: true, icon: 'pencil', ariaLabel: 'Ubah kontrak ' + r.number }}>
										{#snippet children({ errors })}
											<ContractFields {errors} scheme={r.scheme} edit initial={{ end_date: r.end_date, first: r.share_ratio?.first, second: r.share_ratio?.second, note: r.note }} livestock={data.livestockOpts} />
										{/snippet}
									</FormDialog>
									<FormDialog title="Selesaikan Kontrak {r.number}" description="Kontrak yang diselesaikan tidak dapat diubah lagi. Ditolak bila masih ada settlement draft atau disetujui." action="?/completeContract" confirmLabel="Selesaikan Kontrak" hidden={{ contract_id: r.id, version: String(r.version ?? '') }} trigger={{ label: 'Selesaikan', link: true, icon: 'check', ariaLabel: 'Selesaikan kontrak ' + r.number }}>
										{#snippet children({ errors })}
											<Field label="Catatan" optional error={errors.note}>
												{#snippet children(a)}
													<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
												{/snippet}
											</Field>
										{/snippet}
									</FormDialog>
								</span>
							{/if}
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.contracts.rows.length} total={data.contracts.page.total} hasMore={data.contracts.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			</Card>
		{/if}
	{:else if data.tab === 'ternak'}
		{#if data.livestock?.error}
			<Card pad={false}><EmptyState icon="circle-alert" title="Ternak tidak dapat dimuat" description={data.livestock.error}><a class="retry" href={retryHref}>Coba lagi</a></EmptyState></Card>
		{:else if data.livestock && data.livestock.rows.length === 0}
			<Card pad={false}><EmptyState icon="rabbit" title="Tanpa ternak aktif" description="Mitra ini tidak punya ternak yang masih di stok." /></Card>
		{:else if data.livestock}
			<Card pad={false}>
				<DataTable columns={livestockCols} rows={data.livestock.rows} rowKey={(r) => r.livestock_id}>
					{#snippet cell(r, c)}
						{#if c.key === 'eartag'}
							{#if canLivestock}<a href="/animals/{r.livestock_id}">{r.eartag}</a>{:else}{r.eartag}{/if}
						{:else if c.key === 'pen'}
							{r.pen_name ?? '—'}
						{:else if c.key === 'entry'}
							Masuk {date(r.entry_date)}
						{:else if c.key === 'weight'}
							{r.last_weight_g === null ? '—' : weight(r.last_weight_g)}
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.livestock.rows.length} total={data.livestock.page.total} hasMore={data.livestock.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			</Card>
		{/if}
	{:else if data.tab === 'ledger'}
		{#if data.ledger?.error}
			<Card pad={false}><EmptyState icon="circle-alert" title="Ledger tidak dapat dimuat" description={data.ledger.error}><a class="retry" href={retryHref}>Coba lagi</a></EmptyState></Card>
		{:else if data.ledger}
			{#if data.ledger.summary}
				<div class="grid4">
					<StatCard label="Saldo Kewajiban" value={rupiah(data.ledger.summary.balance_amount)} sub="Dari {data.ledger.summary.entry_count.toLocaleString('id-ID')} transaksi" tone="warning" />
				</div>
			{/if}
			{#if data.ledger.rows.length === 0}
				<Card pad={false}><EmptyState icon="handshake" title="Belum ada transaksi ledger" description="Mutasi kewajiban ke mitra ini akan tampil di sini." /></Card>
			{:else}
				<Card pad={false}>
					<DataTable columns={ledgerCols} rows={data.ledger.rows} rowKey={(r) => r.id}>
						{#snippet cell(r, c)}
							{#if c.key === 'date'}
								{date(r.date)}
							{:else if c.key === 'desc'}
								{r.description}
							{:else if c.key === 'amount'}
								{#if r.direction === 'increase'}
									<span class="inc">+ {rupiah(r.amount)}</span> <span class="sub">menambah kewajiban</span>
								{:else if r.direction === 'decrease'}
									<span class="dec">− {rupiah(r.amount)}</span> <span class="sub">mengurangi kewajiban</span>
								{:else}
									{rupiah(r.amount)}
								{/if}
							{:else if c.key === 'balance'}
								{rupiah(r.balance_after_amount)}
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={data.ledger.rows.length} total={data.ledger.page.total} hasMore={data.ledger.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
				</Card>
			{/if}
		{/if}
	{:else if data.tab === 'klaim'}
		{#if data.canClaimWrite}
			<div class="bar">
				<FormDialog title="Tambah Klaim" action="?/createClaim" confirmLabel="Simpan Klaim" trigger={{ label: 'Tambah Klaim' }}>
					{#snippet children({ errors })}
						<ClaimFields {errors} today={data.today} contracts={data.contractOpts} livestock={data.livestockOpts} />
					{/snippet}
				</FormDialog>
			</div>
		{/if}
		{#if data.claims?.error}
			<Card pad={false}><EmptyState icon="circle-alert" title="Klaim tidak dapat dimuat" description={data.claims.error}><a class="retry" href={retryHref}>Coba lagi</a></EmptyState></Card>
		{:else if data.claims}
			{#if data.claims.summary}
				<div class="grid4">
					<StatCard label="Klaim Terbuka" value={data.claims.summary.open_count.toLocaleString('id-ID')} tone={data.claims.summary.open_count > 0 ? 'warning' : 'neutral'} sub={data.claims.summary.open_amount !== undefined ? rupiah(data.claims.summary.open_amount) : undefined} />
				</div>
			{/if}
			{#if data.claims.rows.length === 0}
				<Card pad={false}><EmptyState icon="handshake" title="Belum ada klaim" description="Klaim terkait ternak atau kontrak mitra ini akan tampil di sini." /></Card>
			{:else}
				<Card pad={false}>
					<DataTable columns={claimCols} rows={data.claims.rows} rowKey={(r) => r.id}>
						{#snippet cell(r, c)}
							{#if c.key === 'number'}
								{r.number}
							{:else if c.key === 'date'}
								{date(r.date)}
							{:else if c.key === 'kind'}
								{label(CLAIM_KIND_LABEL, r.kind)}
							{:else if c.key === 'desc'}
								{r.description}
								{#if r.livestock}<span class="sub">{r.livestock.eartag}</span>{/if}
							{:else if c.key === 'amount'}
								{#if r.amount !== undefined}
									<span class={r.direction === 'increase' ? 'inc' : 'dec'}>{r.direction === 'increase' ? '+' : '−'} {rupiah(r.amount)}</span>
								{/if}
							{:else if c.key === 'status'}
								<Badge tone={claimStatusTone(r.status)}>{label(CLAIM_STATUS_LABEL, r.status)}</Badge>
								{#if r.decision_note}<span class="sub">{r.decision_note}</span>{/if}
							{:else if c.key === 'actions'}
								<span class="kf-rowacts">
									{#if data.canClaimWrite && r.allowed_actions.includes('edit')}
										<FormDialog title="Ubah Klaim {r.number}" action="?/updateClaim" confirmLabel="Simpan Perubahan" hidden={{ claim_id: r.id, version: String(r.version) }} trigger={{ label: 'Ubah', link: true, icon: 'pencil', ariaLabel: 'Ubah klaim ' + r.number }}>
											{#snippet children({ errors })}
												<ClaimFields {errors} today={data.today} contracts={data.contractOpts} livestock={data.livestockOpts} initial={{ kind: r.kind, direction: r.direction, amount: r.amount, date: r.date, description: r.description, contract_id: r.contract?.id, livestock_id: r.livestock?.id }} />
											{/snippet}
										</FormDialog>
									{/if}
									{#if data.canSettle && r.allowed_actions.includes('resolve')}
										<FormDialog title="Putuskan Klaim {r.number}" description="Setujui untuk mencatat entri ledger mitra; tolak wajib dengan catatan (minimal 5 karakter)." action="?/resolveClaim" confirmLabel="Simpan Keputusan" hidden={{ claim_id: r.id, version: String(r.version) }} trigger={{ label: 'Putuskan', link: true, icon: 'check', ariaLabel: 'Putuskan klaim ' + r.number }}>
											{#snippet children({ errors })}
												<Field label="Keputusan" error={errors.decision}>
													{#snippet children(a)}
														<select class="kf-select" id={a.id} name="decision" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
															<option value="">Pilih keputusan</option>
															<option value="approve">Setujui</option>
															<option value="reject">Tolak</option>
														</select>
													{/snippet}
												</Field>
												<Field label="Catatan" optional error={errors.note} hint="Wajib bila ditolak.">
													{#snippet children(a)}
														<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
													{/snippet}
												</Field>
											{/snippet}
										</FormDialog>
									{/if}
								</span>
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={data.claims.rows.length} total={data.claims.page.total} hasMore={data.claims.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
				</Card>
			{/if}
		{/if}
	{:else if data.tab === 'settlement'}
		{#if data.canSettle}
			<div class="bar">
				<FormDialog
					title="Susun Settlement"
					description="Baris bagi hasil, potongan biaya, dan klaim disusun server. Gunakan Pratinjau untuk melihat hasilnya sebelum disimpan sebagai draft."
					action="?/createSettlement"
					confirmLabel="Buat Settlement"
					secondary={{ label: 'Pratinjau', action: '?/previewSettlement' }}
					trigger={{ label: 'Susun Settlement' }}
				>
					{#snippet children({ errors, extra, clearExtra })}
						<SettlementFields {errors} today={data.today} contracts={data.contractOpts} preview={(extra?.preview as SettlementPreview | undefined) ?? null} onchange={clearExtra} />
					{/snippet}
				</FormDialog>
			</div>
		{/if}
		{#if data.settlements?.error}
			<Card pad={false}><EmptyState icon="circle-alert" title="Settlement tidak dapat dimuat" description={data.settlements.error}><a class="retry" href={retryHref}>Coba lagi</a></EmptyState></Card>
		{:else if data.settlements}
			{#if data.settlements.summary}
				<div class="grid4">
					<StatCard label="Sisa Settlement" value={rupiah(data.settlements.summary.outstanding_amount)} tone={data.settlements.summary.outstanding_amount > 0 ? 'warning' : 'neutral'} />
				</div>
			{/if}
			{#if data.settlements.rows.length === 0}
				<Card pad={false}><EmptyState icon="handshake" title="Belum ada settlement" description="Settlement kontrak mitra ini akan tampil di sini." /></Card>
			{:else}
				<Card pad={false}>
					<DataTable columns={settlementCols} rows={data.settlements.rows} rowKey={(r) => r.id}>
						{#snippet cell(r, c)}
							{#if c.key === 'number'}
								{r.number}
								{#if r.approved_at}<span class="sub">Disetujui {dateTime(r.approved_at)}</span>{/if}
							{#if r.lines.length}
								<details>
									<summary>Rincian ({r.lines.length})</summary>
									<ul class="lines">
										{#each r.lines as l, i (i)}<li>{label(SETTLEMENT_LINE_LABEL, l.kind)}: {l.description} — {rupiah(l.amount)}</li>{/each}
									</ul>
								</details>
							{/if}
							{#if r.cancellation}<span class="sub">Dibatalkan: {r.cancellation.reason}</span>{/if}
							{:else if c.key === 'contract'}
								{r.contract.number}
							{:else if c.key === 'period'}
								{date(r.period_from)} – {date(r.period_to)}
							{:else if c.key === 'net'}
								{rupiah(r.net_amount)}
							{:else if c.key === 'paid'}
								{rupiah(r.paid_amount)}
							{:else if c.key === 'outstanding'}
								{rupiah(r.outstanding_amount)}
							{:else if c.key === 'status'}
								<Badge tone={settlementStatusTone(r.status)}>{label(SETTLEMENT_STATUS_LABEL, r.status)}</Badge>
							{:else if c.key === 'actions'}
								<span class="kf-rowacts">
									{#if r.allowed_actions.includes('approve')}
										<FormDialog title="Setujui Settlement {r.number}" description="Menyetujui mencatat satu entri ledger mitra sebesar nilai bersih settlement." action="?/approveSettlement" confirmLabel="Setujui" hidden={{ settlement_id: r.id, version: String(r.version) }} trigger={{ label: 'Setujui', link: true, icon: 'check', ariaLabel: 'Setujui settlement ' + r.number }} />
									{/if}
									{#if r.allowed_actions.includes('pay')}
										<FormDialog title="Catat Pembayaran {r.number}" description="Sisa settlement {rupiah(r.outstanding_amount)}. Pembayaran sebagian diperbolehkan." action="?/paySettlement" confirmLabel="Simpan Pembayaran" hidden={{ settlement_id: r.id, version: String(r.version) }} trigger={{ label: 'Bayar', link: true, icon: 'wallet', ariaLabel: 'Catat pembayaran settlement ' + r.number }}>
											{#snippet children({ errors })}
												<div class="kf-grid two">
													<Field label="Tanggal Bayar" error={errors.payment_date}>
														{#snippet children(a)}<input class="kf-input" id={a.id} name="payment_date" type="date" max={data.today} value={data.today} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />{/snippet}
													</Field>
													<Field label="Nominal (Rp)" error={errors.amount}>
														{#snippet children(a)}<input class="kf-input" id={a.id} name="amount" type="text" inputmode="numeric" autocomplete="off" value={r.outstanding_amount} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />{/snippet}
													</Field>
													<Field label="Metode" error={errors.method}>
														{#snippet children(a)}
															<select class="kf-select" id={a.id} name="method" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
																{#each Object.entries(PAY_METHOD_LABEL) as [k, l] (k)}<option value={k}>{l}</option>{/each}
															</select>
														{/snippet}
													</Field>
													<Field label="No. Referensi" optional error={errors.reference_number}>
														{#snippet children(a)}<input class="kf-input" id={a.id} name="reference_number" type="text" autocomplete="off" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />{/snippet}
													</Field>
													<Field label="Catatan" optional wide error={errors.note}>
														{#snippet children(a)}<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>{/snippet}
													</Field>
												</div>
											{/snippet}
										</FormDialog>
									{/if}
									{#if r.allowed_actions.includes('cancel')}
										<FormDialog title="Batalkan Settlement {r.number}" description="Klaim yang terpakai dilepas; settlement yang sudah disetujui dibalik di ledger." action="?/cancelSettlement" confirmLabel="Batalkan Settlement" variant="danger" hidden={{ settlement_id: r.id, version: String(r.version) }} trigger={{ label: 'Batalkan', link: true, variant: 'danger', icon: 'x', ariaLabel: 'Batalkan settlement ' + r.number }}>
											{#snippet children({ errors })}
												<Field label="Alasan" error={errors.reason}>
													{#snippet children(a)}<textarea class="kf-textarea" id={a.id} name="reason" rows="3" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>{/snippet}
												</Field>
											{/snippet}
										</FormDialog>
									{/if}
								</span>
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={data.settlements.rows.length} total={data.settlements.page.total} hasMore={data.settlements.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
				</Card>
			{/if}
		{/if}
	{:else if data.tab === 'biaya'}
		<!-- TODO(design): tab Biaya mitra memakai GET /v1/expenses?partner_id= (07 §7), belum ada di kontrak 06 §5.1 maupun API. -->
		<Card pad={false}><EmptyState icon="handshake" title="Biaya mitra belum tersedia" description="Daftar biaya teralokasi ke mitra ini menunggu dukungan saringan mitra di API." /></Card>
	{:else if data.tab === 'riwayat'}
		<!-- TODO(design): tab Riwayat (audit trail mitra) belum punya endpoint/filter di kontrak. -->
		<Card pad={false}><EmptyState icon="circle-alert" title="Riwayat belum tersedia" description="Riwayat perubahan mitra menunggu endpoint audit per mitra." /></Card>
	{/if}
</div>

<style>
	.banner {
		margin: 0 0 12px;
	}
	.bar {
		display: flex;
		justify-content: flex-end;
	}
	details summary {
		cursor: pointer;
		color: var(--color-brand-700);
		font: 500 13px/18px var(--font-sans);
	}
	.lines {
		margin: 4px 0 0;
		padding-left: 16px;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.badges {
		display: flex;
		gap: 8px;
		margin-bottom: 12px;
	}
	.tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		margin-bottom: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		overflow-x: auto;
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 16px;
		margin-bottom: -1px;
		border-bottom: 2px solid transparent;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
		white-space: nowrap;
	}
	.tabs a.on {
		border-bottom-color: var(--color-brand-600);
		color: var(--color-brand-700);
		font-weight: 600;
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
	.grid4 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 960px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.two {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 960px) {
		.two {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	h3 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 8px 16px;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
	}
	.muted {
		margin: 8px 0 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.sub {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.inc {
		color: var(--color-danger);
		font-weight: 600;
	}
	.dec {
		color: var(--color-success);
		font-weight: 600;
	}
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
