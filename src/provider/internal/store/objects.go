package store

// 对象面：与「集合 / 记录」并存的一层裸对象读写。
//
// 桶根的结构清单（`metadata.json`）、租户成员表（`tenants/<租户>.json`）与租户内容
// （`<租户>/<项目>/<类别>/<资源>`）都不走 `<集合>/<id>.json` 的键映射——它们的键就是
// 对象键本身，所以要按对象键读写与按前缀列举。

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	iofs "io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
)

// Object 是一个对象（或一条记录）的键与元信息。
type Object struct {
	Key       string    // 完整对象键，不含桶名
	Size      int64     // 字节数
	ETag      string    // 对象 ETag（大写十六进制）；目录占位为空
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

// safeObjectKey 校验对象键不含路径穿越段。
func safeObjectKey(key string) (string, error) {
	k := objectKey(key)
	for _, seg := range strings.Split(k, "/") {
		if seg == ".." {
			return "", fmt.Errorf("store: 非法对象键 %q", key)
		}
	}
	return k, nil
}

// md5Hex 计算字节内容的确定性 ETag（32 位大写十六进制，与 OSS 单段对象 ETag 对齐）。
func md5Hex(data []byte) string {
	sum := md5.Sum(data)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// normalizeETag 去掉可选双引号并统一大写。
func normalizeETag(etag string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(etag), `"`))
}

// GetObject 读一个对象；键不存在报 ErrNotFound，其余错误照常上报。
func (fs *fileStore) GetObject(key string) ([]byte, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return nil, err
	}
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	p := filepath.Join(fs.path, filepath.FromSlash(k))
	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("store: %s: %w", key, ErrNotFound)
		}
		return nil, fmt.Errorf("store: read %s: %w", key, err)
	}
	return data, nil
}

// StatObject 读单个对象的元信息；键不存在报 ErrNotFound。
func (fs *fileStore) StatObject(key string) (Object, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return Object{}, err
	}
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	p := filepath.Join(fs.path, filepath.FromSlash(k))
	info, err := os.Stat(p)
	if err != nil {
		if os.IsNotExist(err) {
			return Object{}, fmt.Errorf("store: %s: %w", key, ErrNotFound)
		}
		return Object{}, fmt.Errorf("store: stat %s: %w", key, err)
	}
	if info.IsDir() {
		return Object{Key: k + "/", Size: 0, UpdatedAt: info.ModTime()}, nil
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return Object{}, fmt.Errorf("store: read %s: %w", key, err)
	}
	return Object{
		Key:       k,
		Size:      int64(len(data)),
		ETag:      md5Hex(data),
		UpdatedAt: info.ModTime(),
	}, nil
}

// PutObject 整份写一个对象；键以 / 结尾时写的是目录占位（0 字节）。
func (fs *fileStore) PutObject(key string, data []byte) error {
	_, err := fs.PutObjectIfMatch(key, data, "")
	return err
}

// PutObjectIfMatch 按可选 If-Match 乐观锁写入对象并返回写入后的元信息。
func (fs *fileStore) PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return Object{}, err
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()

	p := filepath.Join(fs.path, filepath.FromSlash(k))
	if strings.HasSuffix(k, "/") {
		if err := os.MkdirAll(p, 0755); err != nil {
			return Object{}, fmt.Errorf("store: mkdir %s: %w", key, err)
		}
		info, err := os.Stat(p)
		if err != nil {
			return Object{}, fmt.Errorf("store: stat %s: %w", key, err)
		}
		return Object{Key: k, Size: 0, UpdatedAt: info.ModTime()}, nil
	}

	if ifMatch != "" {
		want := normalizeETag(ifMatch)
		curData, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				return Object{}, fmt.Errorf("store: %s: %w", key, ErrETagMismatch)
			}
			return Object{}, fmt.Errorf("store: read %s: %w", key, err)
		}
		if md5Hex(curData) != want {
			return Object{}, fmt.Errorf("store: %s: %w", key, ErrETagMismatch)
		}
	}

	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return Object{}, fmt.Errorf("store: mkdir for %s: %w", key, err)
	}
	tmp := p + ".tmp." + generateID()
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return Object{}, fmt.Errorf("store: write %s: %w", key, err)
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return Object{}, fmt.Errorf("store: rename %s: %w", key, err)
	}
	info, err := os.Stat(p)
	if err != nil {
		return Object{}, fmt.Errorf("store: stat %s: %w", key, err)
	}
	return Object{
		Key:       k,
		Size:      int64(len(data)),
		ETag:      md5Hex(data),
		UpdatedAt: info.ModTime(),
	}, nil
}

// DeleteObject 删除单个对象；对象不存在时幂等返回 nil。
func (fs *fileStore) DeleteObject(key string) error {
	k, err := safeObjectKey(key)
	if err != nil {
		return err
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()

	p := filepath.Join(fs.path, filepath.FromSlash(k))
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("store: delete %s: %w", key, err)
	}
	return nil
}

// DeletePrefix 递归删除指定前缀下的全部对象；拒绝空前缀。
func (fs *fileStore) DeletePrefix(prefix string) error {
	clean, err := safeObjectKey(prefix)
	if err != nil {
		return err
	}
	clean = strings.TrimSuffix(clean, "/")
	if clean == "" {
		return errors.New("store: 拒绝删除根前缀")
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()

	p := filepath.Join(fs.path, filepath.FromSlash(clean))
	if err := os.RemoveAll(p); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("store: delete prefix %s: %w", prefix, err)
	}
	return nil
}

// ListObjects 按前缀列举。delimiter 为 "/" 时只列当前层，子目录进 Prefixes。
func (fs *fileStore) ListObjects(prefix, delimiter string) (Listing, error) {
	listing := Listing{Objects: []Object{}, Prefixes: []string{}}
	clean, err := safeObjectKey(prefix)
	if err != nil {
		return Listing{}, err
	}
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	var root string
	switch {
	case clean == "":
		root = fs.path
	case strings.HasSuffix(clean, "/"):
		root = filepath.Join(fs.path, filepath.FromSlash(strings.TrimSuffix(clean, "/")))
	default:
		root = filepath.Dir(filepath.Join(fs.path, filepath.FromSlash(clean)))
	}

	err = filepath.WalkDir(root, func(p string, d iofs.DirEntry, err error) error {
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
		etag := ""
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
			if raw, readErr := os.ReadFile(p); readErr == nil {
				etag = md5Hex(raw)
			}
		}
		if !strings.HasPrefix(key, clean) {
			return nil
		}
		rest := strings.TrimPrefix(key, clean)
		if delimiter == "/" {
			if i := strings.Index(rest, "/"); i > 0 {
				listing.Prefixes = append(listing.Prefixes, clean+rest[:i+1])
				if d.IsDir() {
					return iofs.SkipDir
				}
				return nil
			}
		}
		listing.Objects = append(listing.Objects, Object{
			Key:       key,
			Size:      size,
			ETag:      etag,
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
	k, err := safeObjectKey(key)
	if err != nil {
		return nil, err
	}
	body, err := os.bucket.GetObject(k)
	if err != nil {
		var se oss.ServiceError
		if errors.As(err, &se) && (se.Code == "NoSuchKey" || se.StatusCode == http.StatusNotFound) {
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

// StatObject 读单个对象的元信息；NoSuchKey 翻译成 ErrNotFound。
func (os *ossStore) StatObject(key string) (Object, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return Object{}, err
	}
	meta, err := os.bucket.GetObjectMeta(k)
	if err != nil {
		var se oss.ServiceError
		if errors.As(err, &se) && (se.Code == "NoSuchKey" || se.StatusCode == http.StatusNotFound) {
			return Object{}, fmt.Errorf("store: %s: %w", key, ErrNotFound)
		}
		return Object{}, fmt.Errorf("store: stat %s: %w", key, err)
	}
	size, _ := strconv.ParseInt(meta.Get("Content-Length"), 10, 64)
	updatedAt, _ := http.ParseTime(meta.Get("Last-Modified"))
	return Object{
		Key:       k,
		Size:      size,
		ETag:      normalizeETag(meta.Get("Etag")),
		UpdatedAt: updatedAt,
	}, nil
}

// PutObject 整份写一个对象；键以 / 结尾时写 0 字节目录占位。
func (os *ossStore) PutObject(key string, data []byte) error {
	_, err := os.PutObjectIfMatch(key, data, "")
	return err
}

// PutObjectIfMatch 按可选 If-Match 乐观锁写入对象并返回写入后的元信息。
func (os *ossStore) PutObjectIfMatch(key string, data []byte, ifMatch string) (Object, error) {
	k, err := safeObjectKey(key)
	if err != nil {
		return Object{}, err
	}
	if data == nil {
		data = []byte{}
	}
	var opts []oss.Option
	if ifMatch != "" {
		opts = append(opts, oss.IfMatch(ifMatch))
	}
	if err := os.bucket.PutObject(k, bytes.NewReader(data), opts...); err != nil {
		var se oss.ServiceError
		if errors.As(err, &se) && (se.Code == "PreconditionFailed" || se.StatusCode == http.StatusPreconditionFailed) {
			return Object{}, fmt.Errorf("store: %s: %w", key, ErrETagMismatch)
		}
		return Object{}, fmt.Errorf("store: put %s: %w", key, err)
	}
	return os.StatObject(k)
}

// DeleteObject 删除单个对象；对象不存在时幂等返回 nil。
func (os *ossStore) DeleteObject(key string) error {
	k, err := safeObjectKey(key)
	if err != nil {
		return err
	}
	if err := os.bucket.DeleteObject(k); err != nil {
		var se oss.ServiceError
		if errors.As(err, &se) && (se.Code == "NoSuchKey" || se.StatusCode == http.StatusNotFound) {
			return nil
		}
		return fmt.Errorf("store: delete %s: %w", key, err)
	}
	return nil
}

// DeletePrefix 递归删除指定前缀下的全部对象；拒绝空前缀。
func (os *ossStore) DeletePrefix(prefix string) error {
	clean, err := safeObjectKey(prefix)
	if err != nil {
		return err
	}
	if clean == "" {
		return errors.New("store: 拒绝删除根前缀")
	}
	listing, err := os.ListObjects(clean, "")
	if err != nil {
		return err
	}
	for _, obj := range listing.Objects {
		if err := os.bucket.DeleteObject(obj.Key); err != nil {
			var se oss.ServiceError
			if errors.As(err, &se) && (se.Code == "NoSuchKey" || se.StatusCode == http.StatusNotFound) {
				continue
			}
			return fmt.Errorf("store: delete %s: %w", obj.Key, err)
		}
	}
	return nil
}

// ListObjects 按前缀列举。delimiter 为 "/" 时只列当前层，子目录进 Prefixes。
func (os *ossStore) ListObjects(prefix, delimiter string) (Listing, error) {
	listing := Listing{Objects: []Object{}, Prefixes: []string{}}
	clean, err := safeObjectKey(prefix)
	if err != nil {
		return Listing{}, err
	}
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
				ETag:      normalizeETag(obj.ETag),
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
