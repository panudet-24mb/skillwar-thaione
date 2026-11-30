package auth

import "testing"

// 1103701234563 is a made-up number with a valid checksum.
const sampleID = "1103701234563"

func TestValidThaiID(t *testing.T) {
	if !ValidThaiID(sampleID) {
		t.Fatal("valid number rejected")
	}
	for _, bad := range []string{"1103701234564", "12345", "11037012345a3", ""} {
		if ValidThaiID(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestMaskThaiID(t *testing.T) {
	if got := MaskThaiID(sampleID); got != "x-xxxx-xxxxx-56-3" {
		t.Errorf("mask = %q", got)
	}
}

func TestIDVaultLookupSealOpen(t *testing.T) {
	v, err := NewIDVault("a-long-enough-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	if v.Lookup(sampleID) != v.Lookup(sampleID) || v.Lookup(sampleID) == v.Lookup("1103701234571") {
		t.Error("lookup must be stable and differ per number")
	}
	other, _ := NewIDVault("another-long-test-secret")
	if other.Lookup(sampleID) == v.Lookup(sampleID) {
		t.Error("lookup must depend on the secret")
	}
	sealed, err := v.Seal(sampleID)
	if err != nil || sealed == "" || sealed == sampleID {
		t.Fatalf("seal = %q, %v", sealed, err)
	}
	again, _ := v.Seal(sampleID)
	if again == sealed {
		t.Error("seal must use a fresh nonce")
	}
	if got, err := v.Open(sealed); err != nil || got != sampleID {
		t.Fatalf("open = %q, %v", got, err)
	}
	if _, err := other.Open(sealed); err == nil {
		t.Error("another key must not open it")
	}
	if _, err := NewIDVault("short"); err == nil {
		t.Error("short secret accepted")
	}
}
