package dokumen

import (
	"context"
	"encoding/json"
	"strings"

	"afms-api/internal/platform/db"
)

// letterhead adalah identitas farm untuk kop & penutup dokumen. Sumbernya Pengaturan → Umum (general.company) dan
// Pengaturan → Template Dokumen (document_templates), dengan cadangan kolom tabel farms. Dibaca langsung lewat SQL
// (paket ini tidak mengimpor admincore); bentuk JSON mengikuti admincore.GeneralSettings / DocumentTemplates.
type letterhead struct {
	name, tagline, address, phone, email, city string
	logoUploadID                               string // Pengaturan → Umum → Logo; "" = tanpa logo

	bankName, bankAccount, bankHolder, paymentInfo string
	signName, signTitle                            string
	invoiceFooter                                  string

	receiptNote, receiverName, receiverTitle string
}

// contact: "telepon · email".
func (k letterhead) contact() string { return joinNonEmpty(" · ", k.phone, k.email) }

type settingsJSON struct {
	Company struct {
		Name         *string `json:"name"`
		Tagline      *string `json:"tagline"`
		Address      *string `json:"address"`
		Phone        *string `json:"phone"`
		Email        *string `json:"email"`
		PaymentInfo  *string `json:"payment_info"`
		LogoUploadID *string `json:"logo_upload_id"`
	} `json:"company"`
}

type templatesJSON struct {
	Bank struct {
		Name          *string `json:"name"`
		AccountNumber *string `json:"account_number"`
		AccountHolder *string `json:"account_holder"`
	} `json:"bank"`
	Signatory struct {
		Name  *string `json:"name"`
		Title *string `json:"title"`
	} `json:"signatory"`
	InvoiceFooter *string `json:"invoice_footer"`
	Receipt       struct {
		Note     *string `json:"note"`
		Receiver struct {
			Name  *string `json:"name"`
			Title *string `json:"title"`
		} `json:"receiver"`
	} `json:"receipt"`
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

// loadLetterhead membaca identitas farm. Kegagalan baca tidak menggagalkan dokumen: kop jatuh ke nama farm saja.
func loadLetterhead(ctx context.Context, q db.Querier, farmID string) letterhead {
	var (
		name               string
		loc, addr, phone   *string
		general, templates []byte
	)
	err := q.QueryRow(ctx, `SELECT f.name, f.location, f.address, f.phone,
			(SELECT value FROM farm_settings WHERE farm_id = f.id AND key = 'general'),
			(SELECT value FROM farm_settings WHERE farm_id = f.id AND key = 'document_templates')
		FROM farms f WHERE f.id = $1`, farmID).Scan(&name, &loc, &addr, &phone, &general, &templates)
	if err != nil {
		return letterhead{name: "AFMS"}
	}
	var g settingsJSON
	var t templatesJSON
	if len(general) > 0 {
		_ = json.Unmarshal(general, &g)
	}
	if len(templates) > 0 {
		_ = json.Unmarshal(templates, &t)
	}
	c := g.Company
	city := strings.TrimSpace(str(loc))
	address := firstNonEmpty(str(c.Address), str(addr))
	// Lokasi farm (farms.location) ikut di kop bila alamat belum menyebutnya, agar kop selalu memuat lokasi.
	if city != "" && !strings.Contains(strings.ToLower(address), strings.ToLower(city)) {
		address = joinNonEmpty(", ", address, city)
	}
	return letterhead{
		name:          firstNonEmpty(str(c.Name), name),
		tagline:       strings.TrimSpace(str(c.Tagline)),
		logoUploadID:  strings.TrimSpace(str(c.LogoUploadID)),
		address:       address,
		phone:         firstNonEmpty(str(c.Phone), str(phone)),
		email:         strings.TrimSpace(str(c.Email)),
		city:          city,
		bankName:      strings.TrimSpace(str(t.Bank.Name)),
		bankAccount:   strings.TrimSpace(str(t.Bank.AccountNumber)),
		bankHolder:    strings.TrimSpace(str(t.Bank.AccountHolder)),
		paymentInfo:   strings.TrimSpace(str(c.PaymentInfo)),
		signName:      strings.TrimSpace(str(t.Signatory.Name)),
		signTitle:     strings.TrimSpace(str(t.Signatory.Title)),
		invoiceFooter: strings.TrimSpace(str(t.InvoiceFooter)),
		receiptNote:   strings.TrimSpace(str(t.Receipt.Note)),
		receiverName:  strings.TrimSpace(str(t.Receipt.Receiver.Name)),
		receiverTitle: strings.TrimSpace(str(t.Receipt.Receiver.Title)),
	}
}
