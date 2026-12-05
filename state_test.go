package main

import (
	"context"
	"testing"
)

func TestEvaluateSnapshotWaitsForRequiredFields(t *testing.T) {
	vs := NewVehicleState(nil, &Config{}, nil)

	// A trigger before any data must not touch the (nil) database.
	vs.EvaluateSnapshot(context.Background())
	if vs.HasSnapshot {
		t.Fatal("snapshot stored without any fields")
	}

	vs.UpdateField("location/latitude", "58.72671")
	vs.UpdateField("location/longitude", "5.667021")
	vs.UpdateField("drivetrain/mileage", "46966")
	vs.UpdateField("drivetrain/soc", "not-a-number")
	if got := vs.missingFields(); len(got) != 1 || got[0] != "drivetrain/soc" {
		t.Fatalf("missing = %v, want [drivetrain/soc]", got)
	}

	vs.UpdateField("drivetrain/soc", "54.6")
	if got := vs.missingFields(); len(got) != 0 {
		t.Fatalf("missing = %v, want none", got)
	}
}
