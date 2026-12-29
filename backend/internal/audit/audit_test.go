package audit

import (
	"context"
	"testing"
)

func TestSanitizeDetailRemovesSensitiveKeysRecursively(t *testing.T) {
	raw := map[string]any{
		"status":    "active",
		"password":  "rahasia",
		"token":     "jwt-token",
		"email":     "budi@example.com",
		"no_hp":     "08123456789",
		"file_path": "/data/uploads/rahasia.pdf",
		"nested": map[string]any{
			"nama":     "Budi",
			"secret":   "s3cr3t",
			"items":    []any{map[string]any{"token": "abc", "jumlah": float64(2)}},
			"password": "hidden",
			"typed":    map[string]string{"nama": "Ani", "password": "hidden2"},
		},
	}
	got := SanitizeDetail(raw)
	if _, ok := got["password"]; ok {
		t.Fatal("password harus dihapus")
	}
	if _, ok := got["token"]; ok {
		t.Fatal("token harus dihapus")
	}
	if _, ok := got["email"]; ok {
		t.Fatal("email harus dihapus")
	}
	if _, ok := got["no_hp"]; ok {
		t.Fatal("no_hp harus dihapus")
	}
	if _, ok := got["file_path"]; ok {
		t.Fatal("file_path harus dihapus")
	}
	if got["status"] != "active" {
		t.Fatalf("detail aman berubah: %v", got)
	}
	nested, ok := got["nested"].(map[string]any)
	if !ok {
		t.Fatalf("nested bukan map: %T", got["nested"])
	}
	if nested["nama"] != "Budi" {
		t.Fatalf("nama aman berubah: %v", nested["nama"])
	}
	if _, ok := nested["secret"]; ok {
		t.Fatal("secret nested harus dihapus")
	}
	if _, ok := nested["password"]; ok {
		t.Fatal("password nested harus dihapus")
	}
	typed, ok := nested["typed"].(map[string]any)
	if !ok || typed["nama"] != "Ani" {
		t.Fatalf("nested typed map salah: %#v", nested["typed"])
	}
	if _, ok := typed["password"]; ok {
		t.Fatal("password nested typed map harus dihapus")
	}
	items, ok := nested["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items tidak terduga: %#v", nested["items"])
	}
	item, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("item bukan map: %T", items[0])
	}
	if _, ok := item["token"]; ok {
		t.Fatal("token nested harus dihapus")
	}
	if item["jumlah"] != float64(2) {
		t.Fatalf("jumlah nested berubah: %v", item["jumlah"])
	}
	if got := SanitizeDetail(nil); len(got) != 0 {
		t.Fatalf("detail nil harus map kosong: %v", got)
	}
}

func TestRecordRejectsMissingMetadata(t *testing.T) {
	if err := Record(context.Background(), nil, Event{}); err == nil {
		t.Fatal("Record dengan db nil harus error")
	}
}
