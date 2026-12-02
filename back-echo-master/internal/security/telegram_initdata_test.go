package security

import (
	"errors"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func signedInitData(t *testing.T, v *InitDataValidator, authDate time.Time) string {
	t.Helper()
	values := url.Values{}
	values.Set("auth_date", strconv.FormatInt(authDate.Unix(), 10))
	values.Set("query_id", "AAHdF6IQAAAAAN0XohDhrOrc")
	values.Set("user", `{"id":279058397,"first_name":"Muslim","last_name":"","username":"muslim","language_code":"uz"}`)
	return v.Sign(values)
}

func TestInitDataValidAcceptsSignedData(t *testing.T) {
	v := NewInitDataValidator("123456:TEST", time.Hour)
	identity, err := v.Validate(signedInitData(t, v, time.Now()))
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if identity.ID != 279058397 || identity.Username != "muslim" || identity.LanguageCode != "uz" {
		t.Fatalf("unexpected identity: %+v", identity)
	}
}

func TestInitDataRejectsOtherBotToken(t *testing.T) {
	signer := NewInitDataValidator("123456:OTHER", time.Hour)
	v := NewInitDataValidator("123456:TEST", time.Hour)
	if _, err := v.Validate(signedInitData(t, signer, time.Now())); !errors.Is(err, ErrInitDataBadHash) {
		t.Fatalf("expected bad hash, got %v", err)
	}
}

func TestInitDataRejectsTamperedUser(t *testing.T) {
	v := NewInitDataValidator("123456:TEST", time.Hour)
	values, _ := url.ParseQuery(signedInitData(t, v, time.Now()))
	values.Set("user", `{"id":1,"first_name":"Attacker"}`)
	if _, err := v.Validate(values.Encode()); !errors.Is(err, ErrInitDataBadHash) {
		t.Fatalf("expected bad hash, got %v", err)
	}
}

func TestInitDataRejectsExpired(t *testing.T) {
	v := NewInitDataValidator("123456:TEST", time.Hour)
	if _, err := v.Validate(signedInitData(t, v, time.Now().Add(-2*time.Hour))); !errors.Is(err, ErrInitDataExpired) {
		t.Fatalf("expected expired, got %v", err)
	}
}

func TestInitDataRejectsMissingHash(t *testing.T) {
	v := NewInitDataValidator("123456:TEST", time.Hour)
	if _, err := v.Validate("auth_date=1&user=%7B%7D"); !errors.Is(err, ErrInitDataMissingHash) {
		t.Fatalf("expected missing hash, got %v", err)
	}
}

// Known-answer test so the algorithm can't silently drift from Telegram's spec.
func TestInitDataKnownVector(t *testing.T) {
	v := NewInitDataValidator("5768337691:AAH5YkoiEuPk8-FZa32hStHTqXiLPtAEhx8", 0)
	v.now = func() time.Time { return time.Unix(1662771648, 0) }
	initData := "query_id=AAHdF6IQAAAAAN0XohDhrOrc&user=%7B%22id%22%3A279058397%2C%22first_name%22%3A%22Vladislav%22%2C%22last_name%22%3A%22Kibenko%22%2C%22username%22%3A%22vdkfrost%22%2C%22language_code%22%3A%22ru%22%2C%22is_premium%22%3Atrue%7D&auth_date=1662771648&hash=c501b71e775f74ce10e377dea85a7ea24ecd640b223ea86dfe453e0eaed2e2b2"
	identity, err := v.Validate(initData)
	if err != nil {
		t.Fatalf("validate known vector: %v", err)
	}
	if identity.ID != 279058397 || identity.Username != "vdkfrost" {
		t.Fatalf("unexpected identity: %+v", identity)
	}
}
