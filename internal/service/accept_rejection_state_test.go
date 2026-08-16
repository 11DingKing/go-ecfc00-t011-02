package service

import (
	"errors"
	"testing"

	"reserve-patrol/internal/domain"
)

// TestRejectedAcceptanceLeavesTaskSubmitted tries to accept a submitted patrol
// whose coverage is below the threshold. The refused acceptance must leave the
// task exactly as it was, so the officer can still upload the missing trajectory
// and get the patrol accepted afterwards.
func TestRejectedAcceptanceLeavesTaskSubmitted(t *testing.T) {
	svc := newTestService(t)
	gridID, officerID := setupGridAndOfficer(t, svc)

	task, err := svc.CreateTask(gridID, "2026-08-17", route5())
	if err != nil {
		t.Fatal(err)
	}
	if task, err = svc.AssignTask(task.ID, officerID); err != nil {
		t.Fatal(err)
	}
	if task, err = svc.CheckIn(task.ID); err != nil {
		t.Fatal(err)
	}
	if task, err = svc.UploadTrajectory(task.ID, pointsForRoute(2)); err != nil {
		t.Fatal(err)
	}
	if task, err = svc.ReturnEquipment(task.ID); err != nil {
		t.Fatal(err)
	}
	if task, err = svc.SubmitTask(task.ID, "部分路线未完成"); err != nil {
		t.Fatal(err)
	}
	if task.Coverage != 40.0 {
		t.Fatalf("coverage = %.2f%%, want 40.00%%", task.Coverage)
	}

	if _, err := svc.AcceptTask(task.ID); !errors.Is(err, domain.ErrLowCoverage) {
		t.Fatalf("accept with 40%% coverage: err = %v, want ErrLowCoverage", err)
	}

	stored, err := svc.GetTask(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != domain.StatusSubmitted {
		t.Fatalf("after a refused acceptance status = %s, want submitted", stored.Status)
	}
	if stored.AcceptedAt != nil {
		t.Fatalf("after a refused acceptance acceptedAt = %v, want nil", stored.AcceptedAt)
	}

	// The officer completes the route; acceptance now succeeds.
	if _, err := svc.UploadTrajectory(task.ID, pointsForRoute(4)); err != nil {
		t.Fatalf("upload the missing trajectory: %v", err)
	}
	accepted, err := svc.AcceptTask(task.ID)
	if err != nil {
		t.Fatalf("accept at 80%% coverage: %v", err)
	}
	if accepted.Status != domain.StatusAccepted {
		t.Fatalf("status = %s, want accepted", accepted.Status)
	}
	if accepted.AcceptedAt == nil {
		t.Fatal("acceptedAt must be recorded on a successful acceptance")
	}
}
