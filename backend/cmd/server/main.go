package main

import (
	"bytes"
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"megate/internal/config"
	"megate/internal/database"
	"megate/internal/handlers"
	"megate/internal/middleware"

	"github.com/gin-gonic/gin"
)

//go:embed webui/*
var webUI embed.FS

func serveWebUI(r *gin.Engine) http.Handler {
	webFS, err := fs.Sub(webUI, "webui")
	if err != nil {
		log.Fatalf("嵌入前端文件失败: %v", err)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if strings.HasPrefix(req.URL.Path, "/api") {
			r.ServeHTTP(w, req)
			return
		}
		filePath := strings.TrimPrefix(req.URL.Path, "/")
		if filePath == "" {
			filePath = "index.html"
		}
		info, err := fs.Stat(webFS, filePath)
		if err != nil {
			filePath = "index.html"
			info, err = fs.Stat(webFS, filePath)
			if err != nil {
				http.NotFound(w, req)
				return
			}
		}
		data, _ := fs.ReadFile(webFS, filePath)
		http.ServeContent(w, req, filePath, info.ModTime(), bytes.NewReader(data))
	})
}

func main() {
	cfg := config.Load()

	db, err := database.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())
	r.Use(middleware.RequestLogger())

	authH := &handlers.AuthHandler{DB: db, Cfg: cfg}
	bindingH := &handlers.BindingsHandler{DB: db}
	rulesH := &handlers.RulesHandler{DB: db}
	logsH := &handlers.LogsHandler{DB: db}
	dashH := &handlers.DashboardHandler{DB: db}

	groupsH := &handlers.GroupsHandler{DB: db}
	firewallH := &handlers.FirewallHandler{DB: db}
	adminsH := &handlers.AdminsHandler{DB: db}

	r.POST("/api/auth/login", authH.Login)

	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		api.GET("/auth/profile", authH.Profile)
		api.GET("/dashboard/stats", dashH.Stats)

		api.GET("/groups", groupsH.List)
		api.POST("/groups", groupsH.Create)
		api.PUT("/groups/:id", groupsH.Update)
		api.DELETE("/groups/:id", groupsH.Delete)

		api.GET("/firewall/status", firewallH.Status)
		api.POST("/firewall/start", firewallH.Start)
		api.POST("/firewall/stop", firewallH.Stop)
		api.POST("/firewall/restart", firewallH.Restart)

		api.GET("/admins", adminsH.List)
		api.POST("/admins", adminsH.Create)
		api.PUT("/admins/:id", adminsH.Update)
		api.DELETE("/admins/:id", adminsH.Delete)
		api.PUT("/admins/password", adminsH.ChangePassword)

		api.GET("/bindings", bindingH.List)
		api.GET("/bindings/:id", bindingH.Get)
		api.POST("/bindings", bindingH.Create)
		api.PUT("/bindings/:id", bindingH.Update)
		api.DELETE("/bindings/:id", bindingH.Delete)
		api.POST("/bindings/:id/online", bindingH.Online)
		api.PUT("/bindings/:id/action", bindingH.SetAction)

		api.GET("/rules", rulesH.List)
		api.GET("/rules/:id", rulesH.Get)
		api.POST("/rules", rulesH.Create)
		api.PUT("/rules/:id", rulesH.Update)
		api.DELETE("/rules/:id", rulesH.Delete)

		api.GET("/forward-rules", rulesH.ListForward)
		api.POST("/forward-rules", rulesH.CreateForward)
		api.PUT("/forward-rules/:id", rulesH.UpdateForward)
		api.DELETE("/forward-rules/:id", rulesH.DeleteForward)

		api.GET("/logs", logsH.List)
	}

	// 启动时自动加载已上线设备的 iptables 规则
	if err := firewallH.ApplyAllRules(); err != nil {
		log.Printf("自动加载规则失败: %v", err)
	} else {
		log.Println("已自动加载所有上线设备规则")
	}

	handler := serveWebUI(r)

	log.Printf("MeGate 服务启动 %s", cfg.Listen)
	if err := http.ListenAndServe(cfg.Listen, handler); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
