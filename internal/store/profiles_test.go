package store

import "testing"

func TestProfileCRUD(t *testing.T) {
	db := openTestDB(t)

	p, err := db.CreateProfile("half-size", `{"scalePct":50}`)
	if err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if p.ID == "" {
		t.Fatal("expected a generated profile ID")
	}

	got, err := db.GetProfile(p.ID)
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if got.Name != "half-size" || got.ParamsJSON != `{"scalePct":50}` {
		t.Fatalf("GetProfile = %+v", got)
	}

	byName, err := db.GetProfileByName("half-size")
	if err != nil || byName.ID != p.ID {
		t.Fatalf("GetProfileByName = %+v, %v", byName, err)
	}

	if err := db.UpdateProfile(p.ID, "renamed", `{"scalePct":75}`); err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	got, _ = db.GetProfile(p.ID)
	if got.Name != "renamed" || got.ParamsJSON != `{"scalePct":75}` {
		t.Fatalf("UpdateProfile not applied: %+v", got)
	}

	list, err := db.ListProfiles()
	if err != nil {
		t.Fatalf("ListProfiles: %v", err)
	}
	if len(list) != 1 || list[0].ID != p.ID {
		t.Fatalf("ListProfiles = %+v", list)
	}

	if err := db.DeleteProfile(p.ID); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}
	if _, err := db.GetProfile(p.ID); err == nil {
		t.Fatal("expected error getting deleted profile")
	}
}

func TestCreateProfileRejectsDuplicateName(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.CreateProfile("dup", "{}"); err != nil {
		t.Fatalf("CreateProfile: %v", err)
	}
	if _, err := db.CreateProfile("dup", "{}"); err == nil {
		t.Fatal("expected error creating a profile with a duplicate name")
	}
}

func TestGetProfileMissingErrors(t *testing.T) {
	db := openTestDB(t)
	if _, err := db.GetProfile("nonexistent"); err == nil {
		t.Fatal("expected error for missing profile")
	}
	if _, err := db.GetProfileByName("nonexistent"); err == nil {
		t.Fatal("expected error for missing profile by name")
	}
}

func TestDefaultProfile(t *testing.T) {
	db := openTestDB(t)
	if p, err := db.GetDefaultProfile(); err != nil || p != nil {
		t.Fatalf("no default expected, got %+v, %v", p, err)
	}
	a, _ := db.CreateProfile("a", "{}")
	b, _ := db.CreateProfile("b", "{}")
	if err := db.SetDefaultProfile(a.ID); err != nil {
		t.Fatal(err)
	}
	if err := db.SetDefaultProfile(b.ID); err != nil {
		t.Fatal(err)
	}
	p, _ := db.GetDefaultProfile()
	if p == nil || p.ID != b.ID {
		t.Fatalf("default = %+v, want b", p)
	}
	if got, _ := db.GetProfile(a.ID); got.IsDefault {
		t.Fatal("a should no longer be default")
	}
	if err := db.SetDefaultProfile("missing"); err == nil {
		t.Fatal("expected error for missing profile")
	}
	if p, _ := db.GetDefaultProfile(); p == nil || p.ID != b.ID {
		t.Fatal("failed set must not clear the existing default")
	}
	if err := db.SetDefaultProfile(""); err != nil {
		t.Fatal(err)
	}
	if p, _ := db.GetDefaultProfile(); p != nil {
		t.Fatal("default should be cleared")
	}
}
