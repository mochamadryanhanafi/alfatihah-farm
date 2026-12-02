package mitra

import (
	"encoding/json"
	"strings"
	"testing"

	"afms-api/internal/platform/apperr"
)

func TestOptMembedakanAbsenNullNilai(t *testing.T) {
	var b PartnerBody
	if err := json.Unmarshal([]byte(`{"name":"A","pic_name":null}`), &b); err != nil {
		t.Fatal(err)
	}
	if !b.Name.Present() || b.Name.Val != "A" {
		t.Errorf("name: %+v", b.Name)
	}
	if !b.PicName.Set || !b.PicName.Null || b.PicName.Present() {
		t.Errorf("pic_name null: %+v", b.PicName)
	}
	if b.Phone.Set {
		t.Errorf("phone tidak dikirim harus Set=false: %+v", b.Phone)
	}
}

func fieldsOf(v *Validation) map[string]string {
	out := map[string]string{}
	if err := v.Err(); err != nil {
		for _, f := range apperr.From(err).Fields {
			out[f.Field] = f.Message
		}
	}
	return out
}

func TestValidatePartnerCreateMengumpulkanSemuaGalat(t *testing.T) {
	var b PartnerBody
	_ = json.Unmarshal([]byte(`{"name":"  ","scheme":"x","phone":"12","email":"a@b","bank_account":{"account_number":"xx"}}`), &b)
	v := &Validation{}
	validatePartner(b, true, v)
	got := fieldsOf(v)
	want := map[string]string{
		"name": "Nama mitra wajib diisi.", "scheme": "Skema pembayaran wajib dipilih.", "phone": "Nomor telepon tidak valid.",
		"email": "Format email tidak valid.", "bank_account.account_number": "Nomor rekening tidak valid.",
	}
	for f, m := range want {
		if got[f] != m {
			t.Errorf("%s: %q", f, got[f])
		}
	}
}

func TestValidatePartnerPatchHanyaFieldDikirim(t *testing.T) {
	var b PartnerBody
	_ = json.Unmarshal([]byte(`{"version":1,"pic_name":"  Budi ","phone":null,"bank_account":null}`), &b)
	v := &Validation{}
	cols, name, scheme := validatePartner(b, false, v)
	if v.Failed() || name != "" || scheme != "" {
		t.Fatalf("galat tak terduga: %v %q %q", fieldsOf(v), name, scheme)
	}
	got := map[string]any{}
	for _, c := range cols {
		got[c.Col] = c.Val
	}
	if got["pic_name"] != "Budi" || got["phone"] != nil || got["bank_name"] != nil || got["bank_account_number"] != nil {
		t.Errorf("kolom: %v", got)
	}
	if _, ok := got["name"]; ok {
		t.Error("name tidak dikirim tetapi ikut ditulis")
	}
}

func TestValidatePartnerBatasPanjang(t *testing.T) {
	var b PartnerBody
	b.Name = Opt[string]{Set: true, Val: strings.Repeat("a", 121)}
	b.Scheme = Opt[string]{Set: true, Val: SchemeCustody}
	v := &Validation{}
	validatePartner(b, true, v)
	if fieldsOf(v)["name"] != "Nama mitra maksimal 120 karakter." {
		t.Errorf("%v", fieldsOf(v))
	}
}

func TestRatioOK(t *testing.T) {
	i := func(n int) *int { return &n }
	cases := []struct {
		r  ShareRatio
		ok bool
	}{
		{ShareRatio{i(60), i(40)}, true}, {ShareRatio{i(100), i(0)}, true}, {ShareRatio{i(70), i(20)}, false},
		{ShareRatio{i(-10), i(110)}, false}, {ShareRatio{i(60), nil}, false}, {ShareRatio{}, false},
	}
	for _, c := range cases {
		if ratioOK(c.r) != c.ok {
			t.Errorf("ratioOK(%+v) != %v", c.r, c.ok)
		}
	}
}

func TestSettlementOutstanding(t *testing.T) {
	for _, c := range []struct{ net, paid, want int64 }{{4_000_000, 1_500_000, 2_500_000}, {-700_000, 0, 0}, {0, 0, 0}, {1_000, 1_000, 0}} {
		x := SettlementView{Net: c.net, Paid: c.paid}
		if x.Outstanding() != c.want {
			t.Errorf("net=%d paid=%d: %d, mau %d", c.net, c.paid, x.Outstanding(), c.want)
		}
	}
}

func TestClip(t *testing.T) {
	if got := clip(strings.Repeat("é", 200), 150); len([]rune(got)) != 150 || !strings.HasSuffix(got, "…") {
		t.Errorf("clip: %d rune", len([]rune(got)))
	}
	if clip("pendek", 150) != "pendek" {
		t.Error("clip mengubah teks pendek")
	}
}
