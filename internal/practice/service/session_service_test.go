package service

import (
    "context"
    "errors"
    "testing"

    "github.com/Naufalnajieb/jp_pron_cloud_system_BE/internal/practice/model"
)

// fakeSessionRepository digunakan untuk menguji service tanpa database.
type fakeSessionRepository struct {
    createResult *model.PracticeSession
    getResult *model.PracticeSession
    listResult []model.PracticeSession
    completeResult *model.PracticeSession

    lastExerciseID string
    lastSessionID string
    lastUserID *string
    lastLimit int
    lastOffset int

    createCalled bool
    getCalled bool
    listCalled bool
    completeCalled bool

    createError error
    getError error
    listError error
    completeError error
}

// Create mengembalikan sesi latihan simulasi.
func (r *fakeSessionRepository) Create(
    ctx context.Context,
    userID *string,
    exerciseID string,
) (*model.PracticeSession, error) {
    r.createCalled = true
    r.lastUserID = userID
    r.lastExerciseID = exerciseID

    return r.createResult, r.createError
}

// GetByID mengembalikan sesi berdasarkan ID simulasi.
func (r *fakeSessionRepository) GetByID(
    ctx context.Context,
    id string,
) (*model.PracticeSession, error) {
    r.getCalled = true
    r.lastSessionID = id

    return r.getResult, r.getError
}

// ListByUser mengembalikan riwayat sesi simulasi milik pengguna.
func (r *fakeSessionRepository) ListByUser(
    ctx context.Context,
    userID string,
    limit int,
    offset int,
) ([]model.PracticeSession, error) {
    r.listCalled = true
    r.lastUserID = &userID
    r.lastLimit = limit
    r.lastOffset = offset

    return r.listResult, r.listError
}

// Complete mengembalikan sesi simulasi yang sudah diselesaikan.
func (r *fakeSessionRepository) Complete(
    ctx context.Context,
    id string,
) (*model.PracticeSession, error) {
    r.completeCalled = true
    r.lastSessionID = id

    return r.completeResult, r.completeError
}

// TestCreateReturnsSession memastikan sesi baru berhasil dibuat.
func TestCreateReturnsSession(t *testing.T) {
    exerciseID := "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0"
    userID := "user-001"

    expected := &model.PracticeSession{
        ID: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
        ExerciseID: exerciseID,
        Status: model.StatusInProgress,
    }

    repo := &fakeSessionRepository{
        createResult: expected,
    }

    svc := NewSessionService(repo)

    result, err := svc.Create(
        context.Background(),
        &userID,
        model.CreateSessionInput{
            ExerciseID: exerciseID,
        },
    )

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if result.ID != expected.ID {
        t.Errorf("expected session ID %s, got %s", expected.ID, result.ID)
    }

    if repo.lastExerciseID != exerciseID {
        t.Errorf("expected exercise ID %s, got %s", exerciseID, repo.lastExerciseID)
    }

    if !repo.createCalled {
        t.Error("expected repository Create to be called")
    }
}

// TestCreateRejectsInvalidExerciseID memastikan exercise ID yang tidak valid ditolak.
func TestCreateRejectsInvalidExerciseID(t *testing.T) {
    repo := &fakeSessionRepository{}
    svc := NewSessionService(repo)

    _, err := svc.Create(
        context.Background(),
        nil,
        model.CreateSessionInput{
            ExerciseID: "invalid-exercise-id",
        },
    )

    if !errors.Is(err, model.ErrInvalidInput) {
        t.Errorf("expected ErrInvalidInput, got %v", err)
    }

    if repo.createCalled {
        t.Error("repository Create should not be called")
    }
}

// TestGetByIDReturnsSession memastikan detail sesi berhasil diambil.
func TestGetByIDReturnsSession(t *testing.T) {
    sessionID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

    expected := &model.PracticeSession{
        ID: sessionID,
        ExerciseID: "d978567d-bea1-4c98-a3ac-8b9aa4a1e8e0",
        Status: model.StatusInProgress,
    }

    repo := &fakeSessionRepository{
        getResult: expected,
    }

    svc := NewSessionService(repo)

    result, err := svc.GetByID(context.Background(), sessionID)

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if result.ID != sessionID {
        t.Errorf("expected session ID %s, got %s", sessionID, result.ID)
    }

    if !repo.getCalled {
        t.Error("expected repository GetByID to be called")
    }
}

// TestGetByIDRejectsInvalidID memastikan format session ID yang tidak valid ditolak.
func TestGetByIDRejectsInvalidID(t *testing.T) {
    repo := &fakeSessionRepository{}
    svc := NewSessionService(repo)

    _, err := svc.GetByID(context.Background(), "invalid-session-id")

    if !errors.Is(err, model.ErrInvalidInput) {
        t.Errorf("expected ErrInvalidInput, got %v", err)
    }

    if repo.getCalled {
        t.Error("repository GetByID should not be called")
    }
}

// TestListByUserUsesDefaultLimit memastikan pagination menggunakan limit default 20.
func TestListByUserUsesDefaultLimit(t *testing.T) {
    repo := &fakeSessionRepository{}
    svc := NewSessionService(repo)

    _, err := svc.ListByUser(
        context.Background(),
        "user-001",
        0,
        0,
    )

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if repo.lastLimit != 20 {
        t.Errorf("expected limit 20, got %d", repo.lastLimit)
    }

    if repo.lastOffset != 0 {
        t.Errorf("expected offset 0, got %d", repo.lastOffset)
    }
}

// TestListByUserRejectsInvalidInput memastikan input pagination yang tidak valid ditolak.
func TestListByUserRejectsInvalidInput(t *testing.T) {
    testCases := []struct {
        name string
        userID string
        limit int
        offset int
    }{
        {
            name: "empty user ID",
            userID: "",
            limit: 20,
            offset: 0,
        },
        {
            name: "negative limit",
            userID: "user-001",
            limit: -1,
            offset: 0,
        },
        {
            name: "limit exceeds maximum",
            userID: "user-001",
            limit: 100,
            offset: 0,
        },
        {
            name: "negative offset",
            userID: "user-001",
            limit: 20,
            offset: -1,
        },
    }

    for _, testCase := range testCases {
        t.Run(testCase.name, func(t *testing.T) {
            repo := &fakeSessionRepository{}
            svc := NewSessionService(repo)

            _, err := svc.ListByUser(
                context.Background(),
                testCase.userID,
                testCase.limit,
                testCase.offset,
            )

            if !errors.Is(err, model.ErrInvalidInput) {
                t.Errorf("expected ErrInvalidInput, got %v", err)
            }

            if repo.listCalled {
                t.Error("repository ListByUser should not be called")
            }
        })
    }
}

// TestCompleteReturnsCompletedSession memastikan sesi berhasil diselesaikan.
func TestCompleteReturnsCompletedSession(t *testing.T) {
    sessionID := "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee"

    expected := &model.PracticeSession{
        ID: sessionID,
        Status: model.StatusCompleted,
    }

    repo := &fakeSessionRepository{
        completeResult: expected,
    }

    svc := NewSessionService(repo)

    result, err := svc.Complete(context.Background(), sessionID)

    if err != nil {
        t.Fatalf("expected no error, got %v", err)
    }

    if result.Status != model.StatusCompleted {
        t.Errorf("expected status completed, got %s", result.Status)
    }

    if !repo.completeCalled {
        t.Error("expected repository Complete to be called")
    }
}

// TestCompleteRejectsInvalidID memastikan format session ID yang tidak valid ditolak.
func TestCompleteRejectsInvalidID(t *testing.T) {
    repo := &fakeSessionRepository{}
    svc := NewSessionService(repo)

    _, err := svc.Complete(context.Background(), "invalid-session-id")

    if !errors.Is(err, model.ErrInvalidInput) {
        t.Errorf("expected ErrInvalidInput, got %v", err)
    }

    if repo.completeCalled {
        t.Error("repository Complete should not be called")
    }
}