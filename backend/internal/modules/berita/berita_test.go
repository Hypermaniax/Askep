package berita

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"askep/backend/internal/modules/asrama"
	"github.com/google/uuid"
)

func TestSlugify(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Kegiatan Bakti Sosial!", "kegiatan-bakti-sosial"},
		{"  --Hello   World-- ", "hello-world"},
		{"Berita 2026: Asrama Putra", "berita-2026-asrama-putra"},
		{"Prestasi 🏆 Santri", "prestasi-santri"},
		{"!!!", ""},
		{"   ", ""},
	}
	for _, tc := range cases {
		if got := slugify(tc.input); got != tc.want {
			t.Fatalf("slugify(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestSlugCandidate(t *testing.T) {
	if got := slugCandidate("kegiatan", 1); got != "kegiatan" {
		t.Fatalf("sequence 1 = %q", got)
	}
	if got := slugCandidate("kegiatan", 2); got != "kegiatan-2" {
		t.Fatalf("sequence 2 = %q", got)
	}
	if got := slugCandidate("kegiatan", 12); got != "kegiatan-12" {
		t.Fatalf("sequence 12 = %q", got)
	}
	longBase := strings.Repeat("a", maxSlugLength)
	candidate := slugCandidate(longBase, 2)
	if len(candidate) > maxSlugLength || !strings.HasSuffix(candidate, "-2") {
		t.Fatalf("kandidat slug terlalu panjang: len=%d candidate=%q", len(candidate), candidate)
	}
	base := slugBaseFromJudul("!!!")
	if base != "berita" {
		t.Fatalf("base fallback = %q", base)
	}
}

func TestNormalizeSlugInput(t *testing.T) {
	got, err := normalizeSlugInput("  Berita Baru!  ")
	if err != nil || got != "berita-baru" {
		t.Fatalf("normalize slug = %q err=%v", got, err)
	}
	if _, err := normalizeSlugInput("!!!"); err == nil {
		t.Fatal("slug kosong harus ditolak")
	} else if validationErr, ok := err.(*ValidationError); !ok || validationErr.Field != "slug" {
		t.Fatalf("error slug tidak sesuai: %v", err)
	}
	if _, err := normalizeSlugInput(strings.Repeat("a", maxSlugLength+1)); err == nil {
		t.Fatal("slug > 200 harus ditolak")
	}
}

func TestRequiredAndOptionalText(t *testing.T) {
	if _, err := requiredText("   ", "judul", "Judul berita", maxJudulLength); err == nil {
		t.Fatal("teks spasi harus ditolak")
	} else if validationErr, ok := err.(*ValidationError); !ok || validationErr.Field != "judul" {
		t.Fatalf("field error tidak sesuai: %v", err)
	}
	got, err := requiredText("  Judul  ", "judul", "Judul berita", maxJudulLength)
	if err != nil || got != "Judul" {
		t.Fatalf("requiredText = %q err=%v", got, err)
	}
	if _, err := requiredText(strings.Repeat("x", maxJudulLength+1), "judul", "Judul berita", maxJudulLength); err == nil {
		t.Fatal("judul > 180 harus ditolak")
	}
	if value, err := normalizeOptionalText(nil, "ringkasan", "Ringkasan", maxRingkasanLength); err != nil || value != nil {
		t.Fatalf("nil optional = %v err=%v", value, err)
	}
	empty := "   "
	if value, err := normalizeOptionalText(&empty, "ringkasan", "Ringkasan", maxRingkasanLength); err != nil || value != nil {
		t.Fatalf("empty optional = %v err=%v", value, err)
	}
	trimmed := "  ringkas  "
	if value, err := normalizeOptionalText(&trimmed, "ringkasan", "Ringkasan", maxRingkasanLength); err != nil || value == nil || *value != "ringkas" {
		t.Fatalf("trimmed optional = %v err=%v", value, err)
	}
	tooLong := strings.Repeat("x", maxRingkasanLength+1)
	if _, err := normalizeOptionalText(&tooLong, "ringkasan", "Ringkasan", maxRingkasanLength); err == nil {
		t.Fatal("ringkasan > 300 harus ditolak")
	}
}

func TestResolvePublishedFilter(t *testing.T) {
	value, err := resolvePublishedFilter(nil, "")
	if err != nil || value != nil {
		t.Fatalf("filter kosong = %v err=%v", value, err)
	}
	value, err = resolvePublishedFilter(nil, "draft")
	if err != nil || value == nil || *value {
		t.Fatalf("filter draft = %v err=%v", value, err)
	}
	value, err = resolvePublishedFilter(nil, "terbit")
	if err != nil || value == nil || !*value {
		t.Fatalf("filter terbit = %v err=%v", value, err)
	}
	value, err = resolvePublishedFilter(nil, "published")
	if err != nil || value == nil || !*value {
		t.Fatalf("filter published = %v err=%v", value, err)
	}
	if _, err := resolvePublishedFilter(nil, "arsip"); err == nil {
		t.Fatal("status tidak valid harus ditolak")
	}
	trueValue := true
	if _, err := resolvePublishedFilter(&trueValue, "draft"); err == nil {
		t.Fatal("filter bertentangan harus ditolak")
	}
}

func TestAllowedCoverMIME(t *testing.T) {
	if !isAllowedCoverMIME("image/png") || !isAllowedCoverMIME("image/jpeg") {
		t.Fatal("png/jpeg harus diizinkan")
	}
	for _, mime := range []string{"application/pdf", "text/plain", "image/gif", "application/octet-stream"} {
		if isAllowedCoverMIME(mime) {
			t.Fatalf("mime %s tidak boleh diizinkan", mime)
		}
	}
}

func TestResponseDTO(t *testing.T) {
	id := uuid.New()
	slug := "kegiatan-bakti"
	ringkasan := "Ringkas"
	kategori := "Kegiatan"
	coverPath := "berita/a/b.png"
	now := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	item := &Berita{
		ID: id, AsramaID: uuid.New(), Judul: "Kegiatan Bakti", Slug: slug,
		Ringkasan: &ringkasan, Isi: "Isi berita", Kategori: &kategori,
		CoverPath: &coverPath, IsPublished: true, PublishedAt: &now,
		CreatedBy: uuid.New(), CreatedAt: now, UpdatedAt: now,
		Asrama: &asrama.Asrama{Nama: "Asrama Putra", Jenis: asrama.JenisPutra},
	}
	internal := toResponse(item)
	if internal.AsramaNama != "Asrama Putra" || internal.AsramaJenis != "putra" || internal.CoverURL == nil || *internal.CoverURL != "/api/v1/berita/"+id.String()+"/cover" {
		t.Fatalf("respons internal tidak sesuai: %+v", internal)
	}
	public := toPublicResponse(item)
	if public.AsramaNama != "Asrama Putra" || public.AsramaJenis != "putra" || public.CoverURL == nil || *public.CoverURL != "/api/v1/public/berita/"+slug+"/cover" {
		t.Fatalf("respons publik tidak sesuai: %+v", public)
	}
	if public.Slug != slug || public.Isi != "Isi berita" || public.Ringkasan == nil || *public.Ringkasan != ringkasan || public.Kategori == nil || *public.Kategori != kategori || public.PublishedAt == nil {
		t.Fatalf("field publik tidak lengkap: %+v", public)
	}
	item.CoverPath = nil
	if publicCover := toPublicResponse(item).CoverURL; publicCover != nil {
		t.Fatalf("cover_url harus nil tanpa cover: %v", *publicCover)
	}
}

func TestPublicResponseNoSensitiveFields(t *testing.T) {
	item := &Berita{
		ID: uuid.New(), AsramaID: uuid.New(), Judul: "Judul", Slug: "judul",
		Isi: "<script>alert(1)</script>", CreatedBy: uuid.New(),
		Asrama: &asrama.Asrama{Nama: "Asrama Putra", Jenis: "putra"},
	}
	encoded, err := json.Marshal(toPublicResponse(item))
	if err != nil {
		t.Fatalf("marshal publik: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal publik: %v", err)
	}
	for _, forbidden := range []string{"created_by", "created_at", "updated_at", "cover_path", "pembuat_nama", "email", "no_hp", "asrama_id"} {
		if _, exists := decoded[forbidden]; exists {
			t.Fatalf("respons publik tidak boleh memuat %s: %v", forbidden, decoded)
		}
	}
	if decoded["isi"] != "<script>alert(1)</script>" {
		t.Fatalf("isi harus dikembalikan sebagai teks biasa: %v", decoded["isi"])
	}
}

func TestOptionalTextJSON(t *testing.T) {
	var payload UpdateRequest
	if err := json.Unmarshal([]byte(`{"ringkasan":null,"kategori":"  Prestasi  "}`), &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}
	if !payload.Ringkasan.Set || payload.Ringkasan.Value != nil {
		t.Fatalf("ringkasan null tidak terdeteksi: %+v", payload.Ringkasan)
	}
	if !payload.Kategori.Set || payload.Kategori.Value == nil || *payload.Kategori.Value != "  Prestasi  " {
		t.Fatalf("kategori string tidak terdeteksi: %+v", payload.Kategori)
	}
	var absent UpdateRequest
	if err := json.Unmarshal([]byte(`{"judul":"Judul"}`), &absent); err != nil {
		t.Fatalf("unmarshal absent: %v", err)
	}
	if absent.Ringkasan.Set || absent.Kategori.Set {
		t.Fatalf("field absen tidak boleh Set: %+v", absent)
	}
}
