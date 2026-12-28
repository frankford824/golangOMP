package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"workflow/domain"
	"workflow/repo"
)

type submittedPreviewer interface {
	PrepareSubmittedPreview(context.Context, *domain.TaskAsset) error
}

func (s *ERPProductImages) SetSubmittedPreviewer(center TaskAssetCenterService) {
	s.previewer, _ = center.(submittedPreviewer)
}

// Pin the source version, never the latest file on the task. An archive
// cannot safely supply a cover by taking its first member.
func (s *taskAssetCenterService) PrepareSubmittedPreview(ctx context.Context, a *domain.TaskAsset) error {
	task, err := s.requireTask(ctx, a.TaskID)
	if err != nil {
		return err
	}
	v := s.buildBoundTaskAssetVersion(a, task)
	if !isDerivedPreviewGenerationCandidate(v) {
		return fmt.Errorf("source %d has no renderable cover", a.ID)
	}
	var id int64
	if a.AssetID != nil {
		id = *a.AssetID
	}
	if s.mediaJobs != nil {
		_, _, e := s.enqueueMediaPreview(ctx, a.TaskID, id, v, 0, true)
		if e != nil {
			return e
		}
		return errors.New("submitted preview queued")
	}
	return s.ensureDerivedPreviewVersion(ctx, a.TaskID, id, a.ID, a.UploadedBy)
}

func blankImagePair(p *domain.ERPProduct) bool {
	return p != nil && p.ImageFields != nil && strings.TrimSpace(p.ImageFields.Pic) == "" && strings.TrimSpace(p.ImageFields.PicBig) == "" && strings.TrimSpace(p.ImageURL) == ""
}

// Only submit a preview of the whole submitted group. No source file,
// arbitrary reference or individual member of a set may be published.
func (s *ERPProductImages) fillSubmittedImage(ctx context.Context, j repo.SubmittedImageJob) error {
	snapshot, err := s.repo.SubmittedImage(ctx, j)
	if err != nil || snapshot.SKU == "" {
		return err
	}
	sku := snapshot.SKU
	cur, err := s.current(ctx, sku)
	if err != nil || !blankImagePair(cur) {
		return err
	}
	if snapshot.PreviewID == 0 {
		source, e := s.repo.ActiveAsset(ctx, snapshot.SourceID)
		if e != nil {
			return e
		}
		if s.previewer == nil || source == nil || source.TaskID != j.TaskID || !source.AssetType.IsSource() {
			return errors.New("submitted image source unavailable")
		}
		if e := s.previewer.PrepareSubmittedPreview(ctx, source); e != nil {
			return e
		}
		snapshot, err = s.repo.SubmittedImage(ctx, j)
		if err != nil || snapshot.SKU != sku {
			return err
		}
		if snapshot.PreviewID <= 0 {
			return errors.New("submitted preview not ready")
		}
	}
	return s.withLease(ctx, sku, func(ctx context.Context, token string) error {
		a, e := s.repo.ActiveAsset(ctx, snapshot.PreviewID)
		if e != nil {
			return e
		}
		if a == nil || a.TaskID != j.TaskID || !a.AssetType.IsPreview() || a.SourceAssetVersionID == nil || *a.SourceAssetVersionID != snapshot.SourceID ||
			(a.ScopeSKUCode != nil && *a.ScopeSKUCode != "" && *a.ScopeSKUCode != sku) || !isProductManagementERPImageAsset(a) {
			return errors.New("submitted preview ownership mismatch")
		}
		link := s.signer.BuildImageURL(a)
		if link == nil {
			return errors.New("cannot sign submitted preview")
		}
		guard := func(ctx context.Context, write func(context.Context)) error {
			latest, e := s.current(ctx, sku)
			if e != nil {
				return e
			}
			if !blankImagePair(latest) {
				return errERPImageChanged
			}
			writeCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			return s.repo.WithSubmittedImage(writeCtx, j, snapshot, write)
		}
		e = s.publishGuarded(ctx, sku, token, cur, s.signer.displayPair(*link), guard)
		if errors.Is(e, errERPImageChanged) {
			return nil
		}
		return e
	})
}

var errERPImageChanged = errors.New("ERP 商品图已变更，保留当前图片")

func manualImage(r *domain.ProductManagementRecord) bool {
	return r.ImageSelectionMode == domain.ProductManagementImageSelectionManual || r.ImageSource == domain.ProductManagementImageSourceManual || r.ImageSource == domain.ProductManagementImageSourceERPProduct
}

// Only a managed link to this task and SKU can be replaced automatically.
// Unrecognized and externally hosted images belong to the operator.
func (s *ERPProductImages) allowFinalImage(ctx context.Context, taskID int64, sku string, p *domain.ERPProduct) (bool, error) {
	if p == nil || p.ImageFields == nil {
		return false, errors.New("missing ERP image slots")
	}
	if blankImagePair(p) {
		return true, nil
	}
	checked := false
	for _, raw := range []string{p.ImageFields.Pic, p.ImageFields.PicBig} {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		u, e := url.Parse(raw)
		if e != nil {
			return false, nil
		}
		if ref, ok := s.proxyReference(raw); ok {
			a, e := s.repo.ActiveAsset(ctx, ref.VersionID)
			if errors.Is(e, sql.ErrNoRows) {
				return false, nil
			}
			if e != nil {
				return false, e
			}
			if a == nil || a.TaskID != taskID || a.AssetType.IsERPProductImage() || a.ScopeSKUCode != nil && *a.ScopeSKUCode != "" && *a.ScopeSKUCode != sku {
				return false, nil
			}
			if !s.signer.Verify(a, u.Query().Get("exp"), u.Query().Get("sig")) {
				return false, nil
			}
			checked = true
			continue
		}
		if id, ok := s.explicitLegacyImageID(u); ok {
			key, e := s.repo.LegacyObjectKeyForSKU(ctx, id, sku)
			if errors.Is(e, sql.ErrNoRows) {
				return false, nil
			}
			if e != nil {
				return false, e
			}
			// A signed planning image belongs to the exact SKU (checked by
			// LegacyObjectKeyForSKU), even after transfer to a design task.
			managed := strings.HasPrefix(key, fmt.Sprintf("erp-product-images/sets/%d/", taskID)) || strings.HasPrefix(key, "tasks/planning-sku-create/upload-sessions/")
			if managed && s.signer.VerifyLegacyImage(id, key, u.Query().Get("exp"), u.Query().Get("sig")) {
				checked = true
				continue
			}
		}
		return false, nil
	}
	return checked, nil
}

// On a whole-task retry, already verified sibling SKUs must not be written
// again just because a fresh signature has a later expiry. Signature renewal
// remains the responsibility of the existing image checker.
func samePublishedERPVersion(want, have domain.ERPProductImageFields) bool {
	same := func(a, b string) bool {
		x, e := url.Parse(a)
		if e != nil || !strings.HasPrefix(x.Path, ERPImageProxyPathPrefix+"/") {
			return false
		}
		y, e := url.Parse(b)
		return e == nil && x.Scheme == y.Scheme && x.Host == y.Host && x.Path == y.Path && x.Query().Get("size") == y.Query().Get("size")
	}
	return same(want.Pic, have.Pic) && same(want.PicBig, have.PicBig)
}

func (s *ERPProductImages) guardFinalWrite(ctx context.Context, taskID int64, sku string, before *domain.ERPProduct) error {
	latest, err := s.current(ctx, sku)
	if err != nil {
		return fmt.Errorf("%w: %v", errERPImageReadbackPending, err)
	}
	if *latest.ImageFields != *before.ImageFields {
		return errERPImageChanged
	}
	allowed, err := s.allowFinalImage(ctx, taskID, sku, latest)
	if err != nil {
		return err
	}
	if !allowed {
		return errERPImageChanged
	}
	return nil
}
