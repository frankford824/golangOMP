package workers

import (
	"context"
	"errors"
	"testing"
	"time"

	"workflow/domain"
	"workflow/repo"
	"workflow/service"
)

type asyncOutboxTestTx struct{}

func (asyncOutboxTestTx) IsTx() {}

type asyncOutboxTxRunner struct{}

func (asyncOutboxTxRunner) RunInTx(_ context.Context, fn func(repo.Tx) error) error {
	return fn(asyncOutboxTestTx{})
}

type asyncProjectionRepoStub struct {
	taskItems       []repo.TaskERPOutboxItem
	searchItems     []repo.SearchReindexOutboxItem
	taskSucceeded   []int64
	taskRetried     []int64
	taskStopped     []int64
	stopReasons     []string
	taskRetryAlert  bool
	searchApplied   []int64
	searchSucceeded []int64
	searchRetried   []int64
	searchApplyErr  error
}

func (s *asyncProjectionRepoStub) ClaimTaskERPOutbox(context.Context, repo.Tx, string, time.Time, time.Time, int) ([]repo.TaskERPOutboxItem, error) {
	return s.taskItems, nil
}
func (s *asyncProjectionRepoStub) MarkTaskERPOutboxSucceeded(_ context.Context, _ repo.Tx, id int64, _ string) error {
	s.taskSucceeded = append(s.taskSucceeded, id)
	return nil
}
func (s *asyncProjectionRepoStub) StopTaskFilingOutbox(_ context.Context, _ repo.Tx, id int64, _ string, reason string) error {
	s.taskStopped = append(s.taskStopped, id)
	s.stopReasons = append(s.stopReasons, reason)
	return nil
}
func (s *asyncProjectionRepoStub) MarkTaskERPOutboxRetry(_ context.Context, _ repo.Tx, id int64, _ string, _ string, _ time.Time, alert bool) error {
	s.taskRetried = append(s.taskRetried, id)
	s.taskRetryAlert = alert
	return nil
}
func (s *asyncProjectionRepoStub) ClaimSearchReindexOutbox(context.Context, repo.Tx, string, time.Time, time.Time, int) ([]repo.SearchReindexOutboxItem, error) {
	return s.searchItems, nil
}
func (s *asyncProjectionRepoStub) ApplySearchReindex(_ context.Context, _ repo.Tx, item repo.SearchReindexOutboxItem) error {
	s.searchApplied = append(s.searchApplied, item.ID)
	return s.searchApplyErr
}
func (s *asyncProjectionRepoStub) MarkSearchReindexOutboxSucceeded(_ context.Context, _ repo.Tx, id int64, _ string) error {
	s.searchSucceeded = append(s.searchSucceeded, id)
	return nil
}
func (s *asyncProjectionRepoStub) MarkSearchReindexOutboxRetry(_ context.Context, _ repo.Tx, id int64, _ string, _ string, _ time.Time) error {
	s.searchRetried = append(s.searchRetried, id)
	return nil
}

type taskERPProcessorStub struct{ err error }

func (s taskERPProcessorStub) ProcessTaskERPOutbox(context.Context, repo.TaskERPOutboxItem) error {
	return s.err
}

func TestTaskERPOutboxWorkerMarksSuccessAndRetry(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	repository := &asyncProjectionRepoStub{taskItems: []repo.TaskERPOutboxItem{{ID: 1, TaskID: 42, JobType: "task_filing", Attempt: 1}}}
	worker := NewTaskERPOutboxWorker(repository, asyncOutboxTxRunner{}, taskERPProcessorStub{}, AsyncOutboxWorkerConfig{}, nil)
	worker.now = func() time.Time { return now }
	worker.token = func() string { return "lease" }
	processed, err := worker.RunOnce(context.Background())
	if err != nil || processed != 1 || len(repository.taskSucceeded) != 1 || len(repository.taskRetried) != 0 {
		t.Fatalf("success result processed=%d err=%v succeeded=%v retried=%v", processed, err, repository.taskSucceeded, repository.taskRetried)
	}

	repository = &asyncProjectionRepoStub{taskItems: []repo.TaskERPOutboxItem{{ID: 2, TaskID: 42, JobType: "task_filing", Attempt: 5}}}
	worker = NewTaskERPOutboxWorker(repository, asyncOutboxTxRunner{}, taskERPProcessorStub{err: errors.New("ERP unavailable")}, AsyncOutboxWorkerConfig{AlertAfterAttempt: 5}, nil)
	worker.now = func() time.Time { return now }
	worker.token = func() string { return "lease" }
	processed, err = worker.RunOnce(context.Background())
	if err != nil || processed != 1 || len(repository.taskSucceeded) != 0 || len(repository.taskRetried) != 1 || !repository.taskRetryAlert {
		t.Fatalf("retry result processed=%d err=%v succeeded=%v retried=%v alert=%v", processed, err, repository.taskSucceeded, repository.taskRetried, repository.taskRetryAlert)
	}
}

func TestSearchReindexOutboxWorkerAppliesOrRetriesAtomically(t *testing.T) {
	now := time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC)
	repository := &asyncProjectionRepoStub{searchItems: []repo.SearchReindexOutboxItem{{ID: 10, EntityType: "task", EntityID: 42, Attempt: 1}}}
	worker := NewSearchReindexOutboxWorker(repository, asyncOutboxTxRunner{}, AsyncOutboxWorkerConfig{}, nil)
	worker.now = func() time.Time { return now }
	worker.token = func() string { return "lease" }
	processed, err := worker.RunOnce(context.Background())
	if err != nil || processed != 1 || len(repository.searchApplied) != 1 || len(repository.searchSucceeded) != 1 || len(repository.searchRetried) != 0 {
		t.Fatalf("success result processed=%d err=%v applied=%v succeeded=%v retried=%v", processed, err, repository.searchApplied, repository.searchSucceeded, repository.searchRetried)
	}

	repository = &asyncProjectionRepoStub{searchItems: []repo.SearchReindexOutboxItem{{ID: 11, EntityType: "task_resource_group", EntityID: 7, Attempt: 1}}, searchApplyErr: errors.New("reindex failed")}
	worker = NewSearchReindexOutboxWorker(repository, asyncOutboxTxRunner{}, AsyncOutboxWorkerConfig{}, nil)
	worker.now = func() time.Time { return now }
	worker.token = func() string { return "lease" }
	processed, err = worker.RunOnce(context.Background())
	if err != nil || processed != 1 || len(repository.searchSucceeded) != 0 || len(repository.searchRetried) != 1 {
		t.Fatalf("retry result processed=%d err=%v succeeded=%v retried=%v", processed, err, repository.searchSucceeded, repository.searchRetried)
	}
}

type countingTaskERPProcessor struct {
	calls int
	err   error
}

func (p *countingTaskERPProcessor) ProcessTaskERPOutbox(context.Context, repo.TaskERPOutboxItem) error {
	p.calls++
	return p.err
}
func TestTaskFilingOutboxStopPolicy(t *testing.T) {
	transient := errors.New("ERP unavailable")
	for _, tc := range []struct {
		name, job                          string
		state                              domain.TaskStatus
		attempt                            int
		err                                error
		calls, stopped, retried, succeeded int
	}{
		{"cancelled before dispatch", "task_filing", domain.TaskStatusCancelled, 1, nil, 0, 1, 0, 0},
		{"historical overdue retry", "task_filing", domain.TaskStatusCompleted, 345, nil, 0, 1, 0, 0},
		{"initial finalization filing", "task_filing", domain.TaskStatusCompleted, 1, nil, 1, 0, 0, 1},
		{"completed missing fields", "task_filing", domain.TaskStatusCompleted, 1, service.ErrTerminalFilingNeedsInput, 1, 1, 0, 0},
		{"transient retry", "task_filing", domain.TaskStatusCompleted, 11, transient, 1, 0, 1, 0},
		{"last attempt failed", "task_filing", domain.TaskStatusInProgress, 12, transient, 1, 1, 0, 0},
		{"last attempt succeeded", "task_filing", domain.TaskStatusCompleted, 12, nil, 1, 0, 0, 1},
		{"image unaffected", "task_image_sync", domain.TaskStatusCompleted, 345, transient, 1, 0, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repository := &asyncProjectionRepoStub{taskItems: []repo.TaskERPOutboxItem{{ID: 22, JobType: tc.job, TaskStatus: tc.state, Attempt: tc.attempt}}}
			processor := &countingTaskERPProcessor{err: tc.err}
			w := NewTaskERPOutboxWorker(repository, asyncOutboxTxRunner{}, processor, AsyncOutboxWorkerConfig{}, nil)
			processed, err := w.RunOnce(context.Background())
			if err != nil || processed != 1 || processor.calls != tc.calls || len(repository.taskStopped) != tc.stopped || len(repository.taskRetried) != tc.retried || len(repository.taskSucceeded) != tc.succeeded {
				t.Fatalf("processed=%d calls=%d stopped=%v retried=%v succeeded=%v err=%v", processed, processor.calls, repository.taskStopped, repository.taskRetried, repository.taskSucceeded, err)
			}
		})
	}
}
