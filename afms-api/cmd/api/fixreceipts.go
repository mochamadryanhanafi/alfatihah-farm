package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"afms-api/internal/app"
	"afms-api/internal/platform/config"
)

// runFixReceipts: `api fix-receipts [--commit]` — merapikan kwitansi lama ke aturan "kwitansi per pembayaran" (05 §3).
// Bawaan PRATINJAU (dijalankan lalu dibatalkan). Wajib: AFMS_IMPORT_FARM_ID, AFMS_IMPORT_ACTOR_EMAIL.
// "--commit" + AFMS_CONFIRM_FIX_RECEIPTS=yes baru menulis. Tidak menghapus apa pun; aman diulang.
func runFixReceipts(cfg config.Config) int {
	farmID := os.Getenv("AFMS_IMPORT_FARM_ID")
	actor := os.Getenv("AFMS_IMPORT_ACTOR_EMAIL")
	if farmID == "" || actor == "" {
		fmt.Fprintln(os.Stderr, "AFMS_IMPORT_FARM_ID dan AFMS_IMPORT_ACTOR_EMAIL wajib diisi (id farm tujuan + email akun yang dicatat di audit).")
		return 2
	}
	commit := len(os.Args) > 2 && os.Args[2] == "--commit"
	if commit && os.Getenv("AFMS_CONFIRM_FIX_RECEIPTS") != "yes" {
		fmt.Fprintln(os.Stderr, "fix-receipts --commit membatalkan/menautkan/menerbitkan kwitansi di farm ini.\n"+
			"Jalankan ulang dengan AFMS_CONFIRM_FIX_RECEIPTS=yes bila Anda sudah memeriksa laporan pratinjau.")
		return 2
	}
	ctx := context.Background()
	a, err := app.New(ctx, cfg, "")
	if err != nil {
		slog.Error("gagal menyiapkan aplikasi", "err", err)
		return 1
	}
	defer a.Close()
	rep, err := app.FixReceipts(ctx, a.DB, farmID, actor, commit)
	if err != nil {
		slog.Error("fix-receipts gagal", "err", err)
		return 1
	}
	mode := "PRATINJAU (tidak ada yang disimpan)"
	if rep.Committed {
		mode = "COMMITTED (sudah ditulis)"
	}
	fmt.Printf("=== fix-receipts — %s ===\n", mode)
	list := func(title string, xs []string) {
		fmt.Printf("%s: %d\n", title, len(xs))
		for _, x := range xs {
			fmt.Println("  -", x)
		}
	}
	list("Ditautkan ke pembayaran (nomor tetap)", rep.Linked)
	list("Dibatalkan (nomor tetap tercatat)", rep.Voided)
	list("Kwitansi baru per pembayaran", rep.Issued)
	fmt.Printf("Nominal kwitansi aktif: sebelum %s · sesudah %s · Σ pembayaran posted %s\n", rupiahDots(rep.ActiveBefore), rupiahDots(rep.ActiveAfter), rupiahDots(rep.PostedPayments))
	if rep.ActiveAfter != rep.PostedPayments {
		fmt.Println("PERHATIAN: nominal kwitansi aktif ≠ Σ pembayaran posted — periksa sebelum commit.")
	}
	return 0
}

// rupiahDots: 3011539 → "Rp 3.011.539" (hanya untuk keluaran terminal perintah ini).
func rupiahDots(n int64) string {
	sign := ""
	if n < 0 {
		sign, n = "-", -n
	}
	s := fmt.Sprintf("%d", n)
	out := make([]byte, 0, len(s)+len(s)/3)
	for i := range len(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, s[i])
	}
	return sign + "Rp " + string(out)
}
