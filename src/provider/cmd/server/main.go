package main

import (
	"log"
	"net/http"

	"github.com/quanttide/qtcloud-provider/internal/config"
	"github.com/quanttide/qtcloud-provider/internal/handler"
	"github.com/quanttide/qtcloud-provider/internal/store"
)

func main() {
	cfg := config.Load()

	st, err := store.New(cfg.Store)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	mux := buildRouter(cfg, st)
	log.Printf("qtcloud-provider starting on %s (store driver=%s path=%s)",
		cfg.Addr, cfg.Store.Driver, cfg.Store.Path)
	if err := http.ListenAndServe(cfg.Addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// buildRouter 组装路由。健康检查之外，产品入口清单的读写（三端清单的服务端数据源）
// 由 handler 挂载，持久层实例直接传给它——建好不传就没有任何路由能用。
//
// /healthz 回带当前存储驱动：部署后一眼看出数据落在本地目录还是对象存储，
// 不必翻日志确认环境变量是否生效。
func buildRouter(cfg *config.Config, st store.Store) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","driver":"` + cfg.Store.Driver + `"}` + "\n"))
	})

	handler.NewProducts(st).Register(mux)
	// 结构清单（桶根 metadata.json）的读面：清单由人写进桶，provider 只读与比对。
	// 没有共享管理员口令这回事——写权限等身份云凭据与项目令牌（alpha.4）。
	handler.NewMetadata(st, cfg.BucketName()).Register(mux)

	return mux
}
