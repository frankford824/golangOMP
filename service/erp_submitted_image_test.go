package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"workflow/domain"
	"workflow/repo"
)

type submittedImagesStub struct {
	imageGapRepoStub
	snapshot repo.SubmittedImage
	assets   map[int64]*domain.TaskAsset
	stale    bool
}

func (r *submittedImagesStub) SubmittedImage(context.Context, repo.SubmittedImageJob) (repo.SubmittedImage, error) {
	return r.snapshot, nil
}
func (r *submittedImagesStub) WithSubmittedImage(ctx context.Context, _ repo.SubmittedImageJob, want repo.SubmittedImage, write func(context.Context)) error {
	if r.stale || want != r.snapshot {
		return repo.ErrConflict
	}
	write(ctx)
	return nil
}
func (r *submittedImagesStub) ActiveAsset(_ context.Context, id int64) (*domain.TaskAsset, error) {
	return r.assets[id], nil
}

func submittedFixture(t *testing.T) (*ERPProductImages, *submittedImagesStub, *erpImageTestBridge, *int) {
	t.Helper()
	code, key, final := "CGK007949", "tasks/submitted/preview.webp", "tasks/delivery/final.jpg"
	id := int64(71)
	r := &submittedImagesStub{snapshot: repo.SubmittedImage{SKU: code, SourceID: id, PreviewID: 72}, assets: map[int64]*domain.TaskAsset{
		72: {ID: 72, TaskID: 5, FileName: "preview.webp", ScopeSKUCode: &code, AssetType: "preview", SourceAssetVersionID: &id, StorageKey: &key},
		73: {ID: 73, TaskID: 5, FileName: "final.jpg", ScopeSKUCode: &code, AssetType: "delivery", StorageKey: &final},
	}}
	p := &domain.ERPProduct{SKUID: code, ProductName: "poster", IID: "series", ImageFields: &domain.ERPProductImageFields{}}
	writes := 0
	bridge := &erpImageTestBridge{readback: p, onWrite: func(payload domain.ERPProductUpsertPayload) {
		writes++
		if payload.SKUID != code || payload.Operation != "product_management_image_sync" || payload.CostPrice != nil || payload.Pic != payload.PicBig+"&size=small" {
			t.Fatalf("unexpected image write %+v", payload)
		}
		p.ImageFields = &domain.ERPProductImageFields{Pic: payload.Pic, PicBig: payload.PicBig}
	}}
	return testImageGapService(r, bridge), r, bridge, &writes
}

func TestSubmittedERPImageLifecycle(t *testing.T) {
	s, r, b, writes := submittedFixture(t)
	ctx := context.Background()
	job := repo.TaskERPOutboxItem{TaskID: 5, TaskStatus: domain.TaskStatusPendingAudit, JobType: "task_image_sync", Payload: []byte(`{"stage":"submitted","task_id":5,"group_id":10,"revision_id":12}`)}
	processor := NewTaskERPOutboxProcessor(nil, nil, nil, nil, nil, s)
	for i := 0; i < 2; i++ {
		if err := processor.ProcessTaskERPOutbox(ctx, job); err != nil {
			t.Fatal(err)
		}
	}
	if *writes != 1 || !strings.Contains(b.readback.ImageFields.PicBig, "/72?") || len(r.confirmed) != 1 {
		t.Fatal("preview publication not idempotent")
	}
	link := *s.signer.BuildImageURL(r.assets[73])
	if err := s.publishProduct(ctx, r.snapshot.SKU, link, 5); err != nil {
		t.Fatal(err)
	}
	if *writes != 2 || b.readback.ImageFields.PicBig != link {
		t.Fatal("final did not replace submission")
	}
	if err := s.publishProduct(ctx, r.snapshot.SKU, link, 5); err != nil || *writes != 2 {
		t.Fatal("replayed unchanged final", err)
	}
	b.readback.ImageFields.Pic = "https://images-erp.sursung.com/manual.jpg"
	if err := s.publishProduct(ctx, r.snapshot.SKU, *s.signer.BuildImageURL(r.assets[72]), 5); !errors.Is(err, errERPImageChanged) || *writes != 2 {
		t.Fatal("manual image overwritten", err)
	}
	job.TaskStatus = domain.TaskStatusCompleted
	b.readback.ImageFields = &domain.ERPProductImageFields{}
	if err := processor.ProcessTaskERPOutbox(ctx, job); err != nil || *writes != 2 {
		t.Fatal("stale submission dispatched")
	}
}

func TestSubmittedERPImageSafety(t *testing.T) {
	for _, tc := range []string{"manual", "one-slot", "reference", "wrong-source", "wrong-sku", "stale", "returned", "unavailable"} {
		t.Run(tc, func(t *testing.T) {
			s, r, b, w := submittedFixture(t)
			a := r.assets[72]
			wantErr := false
			switch tc {
			case "manual":
				b.readback.ImageFields = &domain.ERPProductImageFields{Pic: "manual", PicBig: "manual"}
			case "one-slot":
				b.readback.ImageFields.PicBig = "keep"
			case "reference":
				a.AssetType = "reference"
				wantErr = true
			case "wrong-source":
				r.snapshot.SourceID++
				wantErr = true
			case "wrong-sku":
				code := "CGK007955"
				a.ScopeSKUCode = &code
				wantErr = true
			case "stale":
				r.stale = true
				wantErr = true
			case "returned":
				r.snapshot = repo.SubmittedImage{}
			case "unavailable":
				r.snapshot.PreviewID = 0
				wantErr = true
			}
			err := s.fillSubmittedImage(context.Background(), repo.SubmittedImageJob{TaskID: 5, GroupID: 10, RevisionID: 12})
			if (err != nil) != wantErr || *w != 0 {
				t.Fatal(tc, err, *w)
			}
		})
	}
}

type interruptedERPImageRead struct {
	*erpImageTestBridge
	calls     int
	throttled bool
}

func (b *interruptedERPImageRead) GetProductByID(ctx context.Context, sku string) (*domain.ERPProduct, *domain.AppError) {
	b.calls++
	if b.calls == 2 {
		if b.throttled {
			return nil, domain.NewAppError(domain.ErrCodeInternalError, "rate limited", nil)
		}
		copy := *b.readback
		copy.ImageFields = &domain.ERPProductImageFields{Pic: "manual", PicBig: "manual"}
		return &copy, nil
	}
	return b.erpImageTestBridge.GetProductByID(ctx, sku)
}
func TestSubmittedERPImageLateChangeAndThrottle(t *testing.T) {
	for _, throttled := range []bool{false, true} {
		s, _, b, w := submittedFixture(t)
		s.bridge = &interruptedERPImageRead{erpImageTestBridge: b, throttled: throttled}
		job := repo.SubmittedImageJob{TaskID: 5, GroupID: 10, RevisionID: 12}
		err := s.fillSubmittedImage(context.Background(), job)
		if (err != nil) != throttled || *w != 0 {
			t.Fatal("unexpected dispatch", err, *w)
		}
		if throttled {
			if err := s.fillSubmittedImage(context.Background(), job); err != nil || *w != 1 {
				t.Fatal("retry failed", err, *w)
			}
		}
	}
}

func TestSubmittedERPImageStaleAndMismatchedOutbox(t *testing.T) {
	s, r, _, w := submittedFixture(t)
	processor := NewTaskERPOutboxProcessor(nil, nil, nil, nil, nil, s)
	j := repo.TaskERPOutboxItem{TaskID: 5, TaskStatus: domain.TaskStatusPendingAudit, JobType: "task_image_sync", Payload: []byte(`{"stage":"submitted","task_id":6,"group_id":10,"revision_id":12}`)}
	if err := processor.ProcessTaskERPOutbox(context.Background(), j); err == nil {
		t.Fatal("cross-task payload accepted")
	}
	j.Payload = []byte(`{"stage":"submitted","task_id":5,"group_id":10,"revision_id":12}`)
	r.stale = true
	if err := processor.ProcessTaskERPOutbox(context.Background(), j); !errors.Is(err, repo.ErrConflict) {
		t.Fatal("stale group dispatch", err)
	}
	r.stale = false
	r.snapshot = repo.SubmittedImage{}
	if err := processor.ProcessTaskERPOutbox(context.Background(), j); err != nil || *w != 0 {
		t.Fatal("resubmitted group not skipped", err)
	}
	for _, record := range []*domain.ProductManagementRecord{{ImageSource: domain.ProductManagementImageSourceERPProduct}, {ImageSelectionMode: domain.ProductManagementImageSelectionManual}, {ImageSource: domain.ProductManagementImageSourceManual}} {
		if !manualImage(record) {
			t.Fatal("local manual image unprotected")
		}
	}
}
