package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"workflow/domain"
)

// UploadSharedObject uses the existing NAS upload service under a separate IM namespace.
func UploadSharedObject(ctx context.Context, cfg UploadServiceClientConfig, namespace, key, name, contentType string, actor, size int64, source io.Reader) (*RemoteFileMeta, error) {
	client := NewUploadServiceClient(cfg).(*httpUploadServiceClient)
	kind := domain.TaskAssetTypeReference
	plan, err := client.CreateUploadSession(ctx, RemoteCreateUploadSessionRequest{
		TaskRef: namespace, AssetNo: key, AssetType: kind, VersionNo: 1,
		UploadMode: "small", Filename: name, ExpectedSize: &size, MimeType: contentType, CreatedBy: actor,
	})
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			_ = client.AbortUploadSession(context.WithoutCancel(ctx), RemoteAbortUploadRequest{RemoteUploadID: plan.UploadID})
		}
	}()

	target, err := url.Parse(plan.UploadURL)
	if err != nil || target.Path == "" || !strings.HasPrefix(target.Path, "/upload/") {
		return nil, fmt.Errorf("invalid NAS upload session URL")
	}
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Host == "" {
		return nil, fmt.Errorf("invalid NAS service address")
	}
	base.Path, base.RawPath, base.RawQuery = target.Path, target.RawPath, target.RawQuery
	var prefix bytes.Buffer
	form := multipart.NewWriter(&prefix)
	fields := map[string]string{
		"upload_id": plan.UploadID, "remote_upload_id": plan.UploadID, "task_ref": namespace,
		"asset_no": key, "asset_type": string(kind), "version_no": "1", "filename": name,
		"mime_type": contentType, "expected_size": strconv.FormatInt(size, 10), "file_size": strconv.FormatInt(size, 10),
		"created_by": strconv.FormatInt(actor, 10),
	}
	for name, value := range fields {
		if err := form.WriteField(name, value); err != nil {
			return nil, err
		}
	}
	if _, err := form.CreateFormFile("file", name); err != nil {
		return nil, err
	}
	suffix := []byte("\r\n--" + form.Boundary() + "--\r\n")
	method := strings.ToUpper(plan.Method)
	if method != http.MethodPut && method != http.MethodPost {
		return nil, fmt.Errorf("unsupported NAS upload method")
	}
	body := io.MultiReader(bytes.NewReader(prefix.Bytes()), io.LimitReader(source, size), bytes.NewReader(suffix))
	req, err := http.NewRequestWithContext(ctx, method, base.String(), body)
	if err != nil {
		return nil, err
	}
	req.ContentLength = int64(prefix.Len()+len(suffix)) + size
	req.Header.Set("Content-Type", form.FormDataContentType())
	client.applyCommonHeaders(req, false)
	client.httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(io.LimitReader(response.Body, 65536))
	if err != nil {
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, fmt.Errorf("NAS upload returned HTTP %d", response.StatusCode)
	}
	decoded, err := decodeJSONBytes(data)
	if err != nil {
		return nil, err
	}
	meta := buildRemoteFileMeta(decoded)
	if meta.IsStub || meta.StorageKey == "" || meta.FileSize == nil || *meta.FileSize != size {
		return nil, fmt.Errorf("NAS did not confirm uploaded bytes")
	}
	ok = true
	return meta, nil
}
