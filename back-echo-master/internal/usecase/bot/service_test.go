package bot

import (
	"strings"
	"testing"
)

func TestStartOpensMiniApp(t *testing.T) {
	svc := NewService("https://safar.example.com")
	reply, ok := svc.Handle("/start@SafarBot ref_123", "uz", 1)
	if !ok || reply.WebAppURL != "https://safar.example.com" || reply.ButtonText == "" {
		t.Fatalf("unexpected reply %+v", reply)
	}
	if !strings.Contains(reply.Text, "Haydovçilar") {
		t.Fatal("expected Uzbek welcome")
	}
}

func TestRussianUsersGetRussian(t *testing.T) {
	reply, _ := NewService("https://x").Handle("/start", "ru", 1)
	if !strings.Contains(reply.Text, "Водители") {
		t.Fatalf("expected Russian welcome, got %q", reply.Text)
	}
}

func TestEmptyMessageIgnored(t *testing.T) {
	if _, ok := NewService("https://x").Handle("   ", "uz", 1); ok {
		t.Fatal("expected no reply for empty text")
	}
}

func TestMyIDShowsTelegramID(t *testing.T) {
	reply, ok := NewService("https://x").Handle("/myid", "uz", 279058397)
	if !ok || !strings.Contains(reply.Text, "279058397") || reply.ButtonText != "" {
		t.Fatalf("unexpected reply %+v", reply)
	}
}

func TestStartWithListingPayloadOpensThatListing(t *testing.T) {
	svc := NewService("https://app.example/")
	id := "0193c9b7-7d4e-7b8a-9c3e-2f1a4b5c6d7e"
	reply, ok := svc.Handle("/start l_"+id, "uz", 1)
	if !ok || reply.WebAppURL != "https://app.example/listings/"+id || reply.ButtonText == "" {
		t.Fatalf("deep link reply: %+v", reply)
	}
	reply, _ = svc.Handle("/start something", "uz", 1)
	if reply.WebAppURL != "https://app.example" {
		t.Fatalf("unknown payload should open the app: %+v", reply)
	}
}

func TestStartWithReferralOpensAppWithRef(t *testing.T) {
	svc := NewService("https://safar.test/")
	r, ok := svc.Handle("/start r_abcd2345", "uz", 1)
	if !ok || r.WebAppURL != "https://safar.test/?ref=abcd2345" {
		t.Fatalf("got %+v", r)
	}
	// noto'g'ri kod — oddiy salom
	r, _ = svc.Handle("/start r_<script>", "uz", 1)
	if r.WebAppURL != "https://safar.test" {
		t.Fatalf("bad code must open plain app, got %q", r.WebAppURL)
	}
}
