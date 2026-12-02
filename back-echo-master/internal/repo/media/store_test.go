package media

import (
	"context"
	"errors"
	"testing"

	"github.com/your-org/ai-native-backend-go-echo-template/internal/repo"
)

func TestDiskStore(t *testing.T) {
	ctx := context.Background()
	d, err := NewDiskStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	key := "0b6f4a1e-6a55-4a7e-9a8f-5c0b8f0b2c11.jpg"
	if err := d.Put(ctx, key, []byte("x")); err != nil {
		t.Fatal(err)
	}
	if b, err := d.Get(ctx, key); err != nil || string(b) != "x" {
		t.Fatalf("get: %q %v", b, err)
	}
	// kalit papkadan chiqib keta olmaydi
	if err := d.Put(ctx, "../../etc/passwd", []byte("x")); err == nil {
		t.Fatal("path traversal must be refused")
	}
	if _, err := d.Get(ctx, "../secret.jpg"); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("bad key: %v", err)
	}
	if err := d.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Get(ctx, key); !errors.Is(err, repo.ErrNotFound) {
		t.Fatalf("after delete: %v", err)
	}
}
