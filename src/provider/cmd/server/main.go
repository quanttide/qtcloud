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

	handler.NewProducts(st, cfg.AdminToken).Register(mux)
	// 结构清单（桶根 metadata.json）与租户内容的读面：alpha.3 开的是读，
	// 写接口仍按管理员口令；租户由 X-Qtcloud-Tenant 指定（身份接线前）。
	handler.NewMetadata(st, cfg.AdminToken, cfg.BucketName()).Register(mux)
	handler.NewProjects(st, cfg.AdminToken).Register(mux)

	return mux
}
