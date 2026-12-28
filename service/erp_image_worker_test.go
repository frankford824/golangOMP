package service

import (
	"context"
	"strings"
	"testing"
	"workflow/domain"
	"workflow/repo"
)

type notReadyImageRecords struct {
	repo.ProductManagementRepo
	refreshed bool
}

func (r *notReadyImageRecords) RefreshReadModel(context.Context) error {
	r.refreshed = true
	return nil
}
func (r *notReadyImageRecords) GetByTaskID(context.Context, int64) ([]*domain.ProductManagementRecord, error) {
	return nil, nil
}

func TestERPImageWorkerWithoutPublisherRetriesBeforeMutation(t *testing.T) {
	records := &notReadyImageRecords{}
	svc := NewProductManagementService(records, nil, nil, nil)
	proc := NewTaskERPOutboxProcessor(nil, svc, nil, nil, nil, nil)
	err := proc.ProcessTaskERPOutbox(context.Background(), repo.TaskERPOutboxItem{TaskID: 42, JobType: "task_image_sync"})
	if err == nil || records.refreshed {
		t.Fatalf("unconfigured worker consumed image job: err=%v refreshed=%v", err, records.refreshed)
	}
}

type planningImagesFixture struct {
	imageGapRepoStub
	key     string
	stale   bool
	cleared int
}

func (f *planningImagesFixture) PlanningImageKey(context.Context, string, repo.ERPProductImageRequest) (string, error) {
	return f.key, nil
}
func (f *planningImagesFixture) WithPlanningImage(ctx context.Context, _ string, _ repo.ERPProductImageRequest, key string, write func(context.Context)) error {
	if f.stale || key != f.key {
		return repo.ErrConflict
	}
	write(ctx)
	return nil
}
func (f *planningImagesFixture) FindLegacyObject(_ context.Context, sku, key string) (int64, error) {
	if sku != "SKU1" || f.key != key {
		return 0, repo.ErrConflict
	}
	return 882, nil
}
func (f *planningImagesFixture) ClearReference(context.Context, string, repo.ERPProductImageRequest) error {
	f.cleared++
	return nil
}

func TestPlanningImageSyncFromExactCurrentRevision(t *testing.T) {
	for _, name := range []string{"current", "manual", "partial", "stale", "unbound", "invalid", "foreign"} {
		t.Run(name, func(t *testing.T) {
			key := "tasks/planning-sku-create/upload-sessions/x/pic.png"
			r := &planningImagesFixture{key: key}
			p := &domain.ERPProduct{SKUID: "SKU1", IID: "style", ProductName: "item", ImageFields: &domain.ERPProductImageFields{}}
			source := []byte("\x89PNG\r\n\x1a\n")
			writes := 0
			bridge := &erpImageTestBridge{readback: p, onWrite: func(v domain.ERPProductUpsertPayload) {
				if v.SKUID != "SKU1" || v.CostPrice != nil || v.Operation != "product_management_image_sync" || v.Pic != v.PicBig+"&size=small" || !strings.Contains(v.PicBig, "/erp-product-images/oss/882?") {
					t.Fatal("unexpected payload")
				}
				writes++
				p.ImageFields = &domain.ERPProductImageFields{Pic: v.Pic, PicBig: v.PicBig}
			}}
			wantErr := false
			switch name {
			case "manual":
				p.ImageFields = &domain.ERPProductImageFields{Pic: "https://manual.example/p", PicBig: "https://manual.example/b"}
			case "partial":
				p.ImageFields.Pic = "https://manual.example/p"
			case "stale":
				r.stale = true
				wantErr = true
			case "unbound":
				r.key = ""
				wantErr = true
			case "invalid":
				source = []byte("not an image")
				wantErr = true
			case "foreign":
				r.key = "tasks/some-other-sku/file.jpg"
				wantErr = true
			}
			s := testImageGapService(r, bridge)
			s.oss = erpSetMockStore(map[string][]byte{key: source})
			err := s.publishRequestedReference(context.Background(), "SKU1", "lease", p, repo.ERPProductImageRequest{TaskID: 32, RefID: "r"})
			if (err != nil) != wantErr || (writes == 1) != (name == "current") || (r.cleared == 1) == wantErr {
				t.Fatalf("writes=%d cleared=%d err=%v", writes, r.cleared, err)
			}
		})
	}
}

func (f *planningImagesFixture) LegacyObjectKeyForSKU(_ context.Context, id int64, sku string) (string, error) {
	if id != 882 || sku != "SKU1" {
		return "", repo.ErrConflict
	}
	return f.key, nil
}

func TestERPPlanningAliasOnlyReplacedByOwnSKU(t *testing.T) {
	f := &planningImagesFixture{key: "tasks/planning-sku-create/upload-sessions/1/product.jpg"}
	s := testImageGapService(f, nil)
	url := s.signer.BuildLegacyImageURL(882, f.key)
	pair := s.signer.displayPair(*url)
	p := &domain.ERPProduct{ImageFields: &pair}
	if ok, err := s.allowFinalImage(context.Background(), 99, "SKU1", p); !ok || err != nil {
		t.Fatal(err)
	}
	if ok, _ := s.allowFinalImage(context.Background(), 99, "SKU2", p); ok {
		t.Fatal("wrong SKU")
	}
	pair.PicBig += "x"
	if ok, _ := s.allowFinalImage(context.Background(), 99, "SKU1", p); ok {
		t.Fatal("changed signature")
	}
}
