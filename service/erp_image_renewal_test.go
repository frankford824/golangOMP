package service

import (
	"context"
	"errors"
	"net/url"
	"reflect"
	"testing"
	"time"

	"go.uber.org/zap"
	"workflow/domain"
	"workflow/repo"
)

type renewalStore struct {
	imageGapRepoStub
	key string
}

func (r *renewalStore) LegacyObjectKeyForSKU(_ context.Context, id int64, sku string) (string, error) {
	if sku != "SKU1" || id != 71 {
		return "", repo.ErrConflict
	}
	return r.key, nil
}
func (r *renewalStore) RequiresERPImageSet(context.Context, string) (bool, error) { return true, nil }

func TestERPImageRotationAndExpiryOnFullSet(t *testing.T) {
	for _, tc := range []struct {
		name   string
		age    time.Duration
		rotate bool
		want   bool
	}{
		{"healthy", time.Hour, false, false}, {"expiry", 350 * 24 * time.Hour, false, true}, {"rotation", time.Hour, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			now := time.Now()
			key := "erp-product-images/sets/1/2/3/cover.jpg"
			store := &renewalStore{imageGapRepoStub: imageGapRepoStub{batches: map[string][]string{"": {"SKU1"}}}, key: key}
			old := NewERPImageProxySigner(ERPImageProxyConfig{PublicBaseURL: "https://image.test", SigningSecret: "secret"})
			old.now = func() time.Time { return now.Add(-tc.age) }
			pair := old.displayPair(*old.BuildLegacyImageURL(71, key))
			product := &domain.ERPProduct{SKUID: "SKU1", IID: "series", ProductName: "example", ImageFields: &pair}
			writes := 0
			bridge := &erpImageTestBridge{readback: product, onWrite: func(payload domain.ERPProductUpsertPayload) {
				writes++
				if payload.Pic == pair.Pic || payload.PicBig == pair.PicBig || payload.Pic != payload.PicBig+"&size=small" || payload.CostPrice != nil {
					t.Fatal("invalid renewal")
				}
				product.ImageFields = &domain.ERPProductImageFields{Pic: payload.Pic, PicBig: payload.PicBig}
			}}
			s := testImageGapService(store, bridge)
			s.oss = &OSSDirectService{}
			if tc.rotate {
				s.signer = NewERPImageProxySigner(ERPImageProxyConfig{PublicBaseURL: "https://image.test", SigningSecret: "new", PreviousSigningSecret: "secret", PreviousValidUntil: now.Add(time.Hour)})
			}
			s.signer.now = func() time.Time { return now }
			sweep := erpImageGapSweep{}
			err := s.discoverImageGaps(ctx, imageGapBatchStub(func(context.Context, []string) ([]*domain.ERPProduct, error) {
				return []*domain.ERPProduct{product}, nil
			}), &sweep, zap.NewNop())
			if err != nil || (len(sweep.pending) == 1) != tc.want {
				t.Fatal("wrong renewal priority", err, sweep)
			}
			if err = s.checkSKU(ctx, "SKU1", true); err != nil {
				t.Fatal(err)
			}
			if (writes == 1) != tc.want || s.renewalDue(ctx, "SKU1", *product.ImageFields) {
				t.Fatal("missed or repeated renewal")
			}
			if tc.rotate {
				s.signer.now = func() time.Time { return now.Add(2 * time.Hour) }
				for _, raw := range []string{pair.PicBig, product.ImageFields.PicBig} {
					u, _ := url.Parse(raw)
					q := u.Query()
					if s.signer.VerifyLegacyImage(71, key, q.Get("exp"), q.Get("sig")) != (raw == product.ImageFields.PicBig) {
						t.Fatal("rotation extended old signature or broke replacement")
					}
				}
			}
		})
	}
}

func TestERPImageRenewalPreservesLateManualChange(t *testing.T) {
	s, _, b, w := submittedFixture(t)
	initial := *b.readback
	p := domain.ERPProductImageFields{Pic: "https://image.test/p.png", PicBig: "https://image.test/b.png"}
	initial.ImageFields = &p
	manual := domain.ERPProductImageFields{Pic: "https://images-erp.sursung.com/hand.png", PicBig: p.PicBig}
	b.readback.ImageFields = &manual
	changed := domain.ERPProductImageFields{Pic: "https://image.test/new.png", PicBig: p.PicBig}
	err := s.publishCheckedPair(context.Background(), initial.SKUID, "lease", &initial, changed)
	if !errors.Is(err, errERPImageChanged) || *w != 0 || !reflect.DeepEqual(manual, *b.readback.ImageFields) {
		t.Fatal("manual edit lost", err)
	}
}

func TestPlanningSKUWithoutPublisherDoesNotPostOSSLink(t *testing.T) {
	erp := &taskERPOutboxERPStub{}
	proc := NewTaskERPOutboxProcessor(nil, &taskERPOutboxProjectionStub{}, erp, nil)
	id := int64(2)
	err := proc.ProcessTaskERPOutbox(context.Background(), repo.TaskERPOutboxItem{TaskID: 1, TaskSKUItemID: &id, JobType: "planning_sku_sync", Payload: []byte(`{"task_id":1,"task_sku_item_id":2,"sku_code":"SKU1","erp_product_i_id":"iid","erp_product_name":"title","image_ref_id":"ref"}`)})
	if err == nil || len(erp.payloads) != 0 {
		t.Fatal("missing publisher must retry without issuing temporary URL")
	}
}

func TestERPImagesNeverPersistTemporaryOSSURLs(t *testing.T) {
	for _, raw := range []string{"https://oss.test/k?OSSAccessKeyId=id&Expires=10&Signature=s", "https://oss.test/k?x-oss-signature=old", "https://oss.test/k?Signature=s&Expires=1"} {
		if isPublicERPImageURL(raw) {
			t.Fatal("temporary URL accepted")
		}
	}
	if !isPublicERPImageURL("https://example.test/image.png") {
		t.Fatal("stable image rejected")
	}
	assetID := int64(7)
	asset := erpImageProxyTestAsset(10, "tasks/1.jpg")
	asset.AssetID = &assetID
	svc := &productManagementService{assetSearch: productManagementAssetSearchStub{row: &repo.TaskAssetSearchRow{Asset: asset}}, ossDirect: erpSetMockStore(nil)}
	if raw, e := svc.resolveERPImageURL(context.Background(), &domain.ProductManagementRecord{ImageAssetID: &assetID}); raw != "" || e == nil {
		t.Fatal("fallback returned expiring URL")
	}
}
