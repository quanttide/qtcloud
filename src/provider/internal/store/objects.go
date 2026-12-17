package store

// 对象面：与「集合 / 记录」并存的一层裸对象读写。
//
// 桶根的结构清单（`metadata.json`）、租户成员表（`tenants/<租户>.json`）与租户内容
// （`<租户>/<项目>/<类别>/<资源>`）都不走 `<集合>/<id>.json` 的键映射——它们的键就是
// 对象键本身，所以要按对象键读写与按前缀列举。

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// Object 是一个对象（或一条记录）的键与元信息。
type Object struct {
	Key       string    // 完整对象键，不含桶名
	Size      int64     // 字节数
	ETag      string    // 对象 ETag；file 驱动留空
	UpdatedAt time.Time // 最后修改时间
}

// Listing 是一次列举的结果：对象与子前缀分开给。
//
// Delimiter 为空时递归列出全部对象（Prefixes 为空）；Delimiter 为 "/" 时只列当前这层，
// 下一层以子前缀的形式落在 Prefixes（都以 / 结尾）。
type Listing struct {
	Objects  []Object
	Prefixes []string
}

// objectKey 把对象键规整成不含前导斜杠的形式。
func objectKey(key string) string {
	return strings.TrimPrefix(key, "/")
}

// GetObject 读一个对象；键不存在报 ErrNotFound，其余错误照常上报。
func (fs *fileStore) GetObject(key string) ([]byte, error) {
	p := filepath.Join(fs.path, filepath.FromSlash(objectKey(key)))
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("store: %s: %w", key, ErrNotFound)
		}
		return nil, fmt.Errorf("store: read %s: %w", key, err)
	}
	return data, nil
}

// PutObject 整份写一个对象；键以 / 结尾时写的是目录占位（0 字节）。
func (fs *fileStore) PutObject(key string, data []byte) error {
	k := objectKey(key)
	p := filepath.Join(fs.path, filepath.FromSlash(k))
	if strings.HasSuffix(k, "/") {
		if err := os.MkdirAll(p, 0755); err != nil {
			return fmt.Errorf("store: mkdir %s: %w", key, err)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return fmt.Errorf("store: mkdir for %s: %w", key, err)
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("store: write %s: %w", key, err)
	}
	if err := os.Rename(tmp, p); err != nil {
		return fmt.Errorf("store: rename %s: %w", key, err)
	}
	return nil
}

// ListObjects 按前缀列举。delimiter 为 "/" 时只列当前层，子目录进 Prefixes。
func (fs *fileStore) ListObjects(prefix, delimiter string) (Listing, error) {
	listing := Listing{Objects: []Object{}, Prefixes: []string{}}
	clean := objectKey(prefix)
	root := filepath.Join(fs.path, filepath.FromSlash(strings.TrimSuffix(clean, "/")))

	err := filepath.WalkDir(root, func(p string, d iofs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		rel, relErr := filepath.Rel(fs.path, p)
		if relErr != nil {
			return relErr
		}
		if rel == "." {
			return nil
		}
		key := filepath.ToSlash(rel)
		size := int64(0)
		info, statErr := d.Info()
		if statErr != nil {
			return statErr
		}
		if d.IsDir() {
			// 目录按「以 / 结尾的 0 字节对象」处理，与对象存储里的目录占位对齐；
			// 但遍历的起点（root 自己）不算进结果。
			if p == root {
				return nil
			}
			key += "/"
		} else {
			size = info.Size()
		}
		if !strings.HasPrefix(key, clean) {
			return nil
		}
		rest := strings.TrimPrefix(key, clean)
		if delimiter == "/" {
			if i := strings.Index(rest, "/"); i >= 0 {
				listing.Prefixes = append(listing.Prefixes, clean+rest[:i+1])
				return nil
			}
		}
		listing.Objects = append(listing.Objects, Object{
			Key:       key,
			Size:      size,
			UpdatedAt: info.ModTime(),
		})
		return nil
	})
	if err != nil {
		return Listing{}, fmt.Errorf("store: list %s: %w", prefix, err)
	}
	listing.Prefixes = dedupSorted(listing.Prefixes)
	sort.Slice(listing.Objects, func(i, j int) bool { return listing.Objects[i].Key < listing.Objects[j].Key })
	return listing, nil
}

// GetObject 读一个对象；NoSuchKey 翻译成 ErrNotFound，其余错误照常上报。
func (os *ossStore) GetObject(key string) ([]byte, error) {
	body, err := os.bucket.GetObject(objectKey(key))
	if err != nil {
		var se oss.ServiceError
		if errors.As(err, &se) && se.Code == "NoSuchKey" {
			return nil, fmt.Errorf("store: %s: %w", key, ErrNotFound)
		}
		return nil, fmt.Errorf("store: read %s: %w", key, err)
	}
	defer body.Close()
	data, readErr := io.ReadAll(body)
	if readErr != nil {
		return nil, fmt.Errorf("store: read %s: %w", key, readErr)
	}
	return data, nil
}

// PutObject 整份写一个对象；键以 / 结尾时写 0 字节目录占位。
func (os *ossStore) PutObject(key string, data []byte) error {
	if data == nil {
		data = []byte{}
	}
	if err := os.bucket.PutObject(objectKey(key), bytes.NewReader(data)); err != nil {
		return fmt.Errorf("store: put %s: %w", key, err)
	}
	return nil
}

// ListObjects 按前缀列举。delimiter 为 "/" 时只列当前层，子目录进 Prefixes。
func (os *ossStore) ListObjects(prefix, delimiter string) (Listing, error) {
	listing := Listing{Objects: []Object{}, Prefixes: []string{}}
	clean := objectKey(prefix)
	marker := ""
	for {
		opts := []oss.Option{oss.Prefix(clean), oss.MaxKeys(200)}
		if delimiter != "" {
			opts = append(opts, oss.Delimiter(delimiter))
		}
		if marker != "" {
			opts = append(opts, oss.Marker(marker))
		}
		res, err := os.bucket.ListObjects(opts...)
		if err != nil {
			return Listing{}, fmt.Errorf("store: list %s: %w", prefix, err)
		}
		for _, obj := range res.Objects {
			listing.Objects = append(listing.Objects, Object{
				Key:       obj.Key,
				Size:      int64(obj.Size),
				ETag:      strings.ToUpper(strings.Trim(obj.ETag, `"`)),
				UpdatedAt: obj.LastModified,
			})
		}
		listing.Prefixes = append(listing.Prefixes, res.CommonPrefixes...)
		if !res.IsTruncated {
			break
		}
		marker = res.NextMarker
	}
	listing.Prefixes = dedupSorted(listing.Prefixes)
	sort.Slice(listing.Objects, func(i, j int) bool { return listing.Objects[i].Key < listing.Objects[j].Key })
	return listing, nil
}

// dedupSorted 去重并排序子前缀。
func dedupSorted(in []string) []string {
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}
