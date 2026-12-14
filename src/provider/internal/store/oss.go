package store

// ossStore 是 Store 的对象存储实现（阿里云 OSS），生产 FC 用。
//
// 集合与记录映射成对象键：collection "portal" 的 id "home" → 对象 portal/home.json，
// 对象体就是该记录本身的 JSON。对象存储会失联，「读不到」不能伪装成「空」：
// 除「对象不存在」按 store 语义报 not found 外，其余错误一律上报，由调用方决定怎么回。
//
// 桶名走 Config.Path，端点与密钥走 Config.OSS*（环境变量 QTCLOUD_OSS_*）。

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

type ossStore struct {
	bucket *oss.Bucket
}

func newOSSStore(cfg Config) (*ossStore, error) {
	if cfg.Path == "" {
		return nil, fmt.Errorf("store: oss 驱动需要桶名（QTCLOUD_STORE_PATH）")
	}
	// 凭据缺了就当场报错：带着空 AK 建出来的 client 能用，要到第一次读写才失败，
	// 那时只能看到一个笼统的远程错误。
	if cfg.AccessKeyID == "" || cfg.AccessKeySecret == "" {
		return nil, fmt.Errorf("store: oss 驱动需要 QTCLOUD_OSS_ACCESS_KEY_ID 与 QTCLOUD_OSS_ACCESS_KEY_SECRET")
	}
	opts := []oss.ClientOption{oss.UseCname(false)}
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret, opts...)
	if err != nil {
		return nil, fmt.Errorf("store: init oss client: %w", err)
	}
	bucket, err := client.Bucket(cfg.Path)
	if err != nil {
		return nil, fmt.Errorf("store: use bucket %s: %w", cfg.Path, err)
	}
	return &ossStore{bucket: bucket}, nil
}

// key 是记录在桶里的对象键。
func ossKey(collection, id string) string {
	return strings.Trim(collection, "/") + "/" + id + ".json"
}

func (os *ossStore) List(collection string) ([]byte, error) {
	prefix := strings.Trim(collection, "/") + "/"
	items := make([]json.RawMessage, 0)
	ids := make([]string, 0)

	marker := ""
	for {
		res, err := os.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(200))
		if err != nil {
			return nil, fmt.Errorf("store: list %s: %w", collection, err)
		}
		for _, obj := range res.Objects {
			if !strings.HasSuffix(obj.Key, ".json") {
				continue
			}
			ids = append(ids, obj.Key)
		}
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}

	sort.Strings(ids)
	for _, key := range ids {
		body, err := os.bucket.GetObject(key)
		if err != nil {
			return nil, fmt.Errorf("store: read %s: %w", key, err)
		}
		raw, err := io.ReadAll(body)
		body.Close()
		if err != nil {
			return nil, fmt.Errorf("store: read %s: %w", key, err)
		}
		items = append(items, json.RawMessage(raw))
	}
	return json.Marshal(items)
}

func (os *ossStore) Get(collection, id string) ([]byte, error) {
	body, err := os.bucket.GetObject(ossKey(collection, id))
	if err != nil {
		// 只有“对象不存在”按 store 语义报 ErrNotFound；失联、权限、桶名错照常上报，
		// 否则桶配错会被当成“还没写过”，读接口拿种子冒充线上数据。
		var se oss.ServiceError
		if errors.As(err, &se) && se.Code == "NoSuchKey" {
			return nil, fmt.Errorf("store: %s/%s: %w", collection, id, ErrNotFound)
		}
		return nil, fmt.Errorf("store: %s/%s: %w", collection, id, err)
	}
	defer body.Close()
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil, fmt.Errorf("store: read %s/%s: %w", collection, id, err)
	}
	return raw, nil
}

func (os *ossStore) Create(collection string, data []byte) (string, error) {
	id := generateID()
	if err := os.bucket.PutObject(ossKey(collection, id), strings.NewReader(string(data))); err != nil {
		return "", fmt.Errorf("store: create %s/%s: %w", collection, id, err)
	}
	return id, nil
}

func (os *ossStore) Update(collection, id string, data []byte) error {
	exists, err := os.bucket.IsObjectExist(ossKey(collection, id))
	if err != nil {
		return fmt.Errorf("store: stat %s/%s: %w", collection, id, err)
	}
	if !exists {
		return fmt.Errorf("store: %s/%s: %w", collection, id, ErrNotFound)
	}
	if err := os.bucket.PutObject(ossKey(collection, id), strings.NewReader(string(data))); err != nil {
		return fmt.Errorf("store: update %s/%s: %w", collection, id, err)
	}
	return nil
}

// Put 按指定 ID 写入记录，不存在则建。
func (os *ossStore) Put(collection, id string, data []byte) error {
	if !json.Valid(data) {
		return fmt.Errorf("store: %s/%s: 记录不是合法 JSON", collection, id)
	}
	if err := os.bucket.PutObject(ossKey(collection, id), strings.NewReader(string(data))); err != nil {
		return fmt.Errorf("store: put %s/%s: %w", collection, id, err)
	}
	return nil
}

func (os *ossStore) Delete(collection, id string) error {
	exists, err := os.bucket.IsObjectExist(ossKey(collection, id))
	if err != nil {
		return fmt.Errorf("store: stat %s/%s: %w", collection, id, err)
	}
	if !exists {
		return fmt.Errorf("store: %s/%s: %w", collection, id, ErrNotFound)
	}
	if err := os.bucket.DeleteObject(ossKey(collection, id)); err != nil {
		return fmt.Errorf("store: delete %s/%s: %w", collection, id, err)
	}
	return nil
}

func (os *ossStore) Close() error { return nil }
