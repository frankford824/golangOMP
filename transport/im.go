package transport

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"

	"workflow/internal/im"
	"workflow/internal/oa/platform"
)

// NewOAIMRouter exposes the IM module behind the OA session broker.
func NewOAIMRouter(store *im.Store, gateway im.Gateway, coreURL string) http.Handler {
	identity := platform.NewIdentity(coreURL)
	checkAsset := func(source *http.Request, assetID int64) error {
		req, err := http.NewRequestWithContext(source.Context(), http.MethodGet,
			fmt.Sprintf("%s/v1/task-assets/%d/preview", coreURL, assetID), nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", source.Header.Get("Authorization"))
		resp, err := identity.Client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 65536))
		switch resp.StatusCode {
		case http.StatusOK:
			return nil
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return im.ErrDenied
		default:
			return fmt.Errorf("asset preview verification returned HTTP %d", resp.StatusCode)
		}
	}
	checkCard := func(source *http.Request, kind, id string) error {
		var target string
		switch kind {
		case "task":
			n, err := strconv.ParseInt(id, 10, 64)
			if err != nil || n <= 0 {
				return im.ErrInvalid
			}
			target = fmt.Sprintf("%s/v1/tasks/%d", coreURL, n)
		case "sku":
			if !imCardKey.MatchString(id) {
				return im.ErrInvalid
			}
			target = coreURL + "/v1/erp/products/by-code?code=" + url.QueryEscape(id)
		case "expense":
			if !imCardKey.MatchString(id) {
				return im.ErrInvalid
			}
			target = "http://127.0.0.1:18095/oa-api/finance/documents/" + url.PathEscape(id)
		default:
			return im.ErrInvalid
		}
		req, err := http.NewRequestWithContext(source.Context(), http.MethodGet, target, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", source.Header.Get("Authorization"))
		resp, err := identity.Client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 65536))
		switch resp.StatusCode {
		case http.StatusOK:
			return nil
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return im.ErrDenied
		default:
			return fmt.Errorf("business card authorization returned HTTP %d", resp.StatusCode)
		}
	}
	return platform.Trace(identity.Authenticate(im.Router(store, gateway, func(r *http.Request) im.Account {
		a := platform.ActorFrom(r)
		if a.ID <= 0 {
			return im.Account{}
		}
		return im.Account{ID: a.ID, Admin: a.SuperAdmin}
	}, checkAsset, checkCard)))
}

var imCardKey = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,119}$`)
