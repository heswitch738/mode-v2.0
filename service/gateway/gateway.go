package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"mode-v2/common/jwt"

	"github.com/zeromicro/go-zero/core/conf"
)

type Config struct {
	Name    string
	Host    string
	Port    int
	JwtAuth struct {
		Secret string
		Expire int
	}
	Routes []struct {
		Path   string
		Target string
	}
	Log struct {
		Mode  string
		Level string
	}
}

func main() {
	var c Config
	conf.MustLoad("service/gateway/etc/gateway.yaml", &c)
	flag.Parse()

	mux := http.NewServeMux()

	// 无需鉴权的路由
	mux.HandleFunc("/api/user/captcha", proxyHandler("http://127.0.0.1:8085", "/api/user/captcha"))
	mux.HandleFunc("/api/user/login", proxyHandler("http://127.0.0.1:8085", "/api/user/login"))
	mux.HandleFunc("/api/user/register", proxyHandler("http://127.0.0.1:8085", "/api/user/register"))
	mux.HandleFunc("/api/user/permissions", proxyHandler("http://127.0.0.1:8085", "/api/user/permissions"))
	mux.HandleFunc("/api/user/permissions/", proxyHandler("http://127.0.0.1:8085", "/api/user/permissions/"))

	// 考勤（需要鉴权）
	userTarget := "http://127.0.0.1:8085"
	mux.HandleFunc("/api/user/attendance/clock-in", jwtMiddleware(c.JwtAuth.Secret, proxyHandler(userTarget, "/api/user/attendance/clock-in")))
	mux.HandleFunc("/api/user/attendance/clock-out", jwtMiddleware(c.JwtAuth.Secret, proxyHandler(userTarget, "/api/user/attendance/clock-out")))
	mux.HandleFunc("/api/user/attendance/summary", jwtMiddleware(c.JwtAuth.Secret, proxyHandler(userTarget, "/api/user/attendance/summary")))
	mux.HandleFunc("/api/user/attendance", jwtMiddleware(c.JwtAuth.Secret, proxyHandler(userTarget, "/api/user/attendance")))
	mux.HandleFunc("/api/signage/display/", proxyHandler("http://127.0.0.1:8084", "/api/signage/display/"))
	mux.HandleFunc("/api/pay/notify", proxyHandler("http://127.0.0.1:8087", "/api/pay/notify"))

	// 外卖平台回调（无需鉴权，由平台直接调用）
	mux.HandleFunc("/api/order/platform/callback", proxyHandler("http://127.0.0.1:8082", "/api/order/platform/callback"))

	// 支付渠道回调（无需鉴权，由支付渠道回调）
	mux.HandleFunc("/api/pay/callback/", proxyHandler("http://127.0.0.1:8087", "/api/pay/callback/"))

	// 顾客端公开路由（菜单浏览，无需登录）
	menuTarget := "http://127.0.0.1:8081"
	mux.HandleFunc("/api/menu/categories", proxyHandler(menuTarget, "/api/menu/categories"))
	mux.HandleFunc("/api/menu/dishes", proxyHandler(menuTarget, "/api/menu/dishes"))
	// /api/menu/dishes/{id} 用前缀匹配，但需要排除 /api/menu/dishes 的精确匹配
	mux.HandleFunc("/api/menu/dishes/", proxyHandler(menuTarget, "/api/menu/dishes/"))

	// 顾客端登录（无需登录）
	mux.HandleFunc("/api/member/customer/login", proxyHandler("http://127.0.0.1:8086", "/api/member/customer/login"))
	mux.HandleFunc("/api/member/wx/login", proxyHandler("http://127.0.0.1:8086", "/api/member/wx/login"))
	mux.HandleFunc("/api/member/wx/phone", proxyHandler("http://127.0.0.1:8086", "/api/member/wx/phone"))

	// 顾客端认证路由（需要顾客 token）
	orderTarget := "http://127.0.0.1:8082"
	payTarget := "http://127.0.0.1:8087"
	memberTarget := "http://127.0.0.1:8086"

	mux.HandleFunc("/api/order/orders", orderAuthMiddleware(c.JwtAuth.Secret, proxyHandler(orderTarget, "/api/order/orders")))
	mux.HandleFunc("/api/order/orders/", orderAuthMiddleware(c.JwtAuth.Secret, proxyHandler(orderTarget, "/api/order/orders/")))
	mux.HandleFunc("/api/order/tables", orderAuthMiddleware(c.JwtAuth.Secret, proxyHandler(orderTarget, "/api/order/tables")))
	mux.HandleFunc("/api/order/queues", customerMiddleware(c.JwtAuth.Secret, proxyHandler(orderTarget, "/api/order/queues")))
	mux.HandleFunc("/api/order/queues/", customerMiddleware(c.JwtAuth.Secret, proxyHandler(orderTarget, "/api/order/queues/")))
	mux.HandleFunc("/api/pay/create", customerMiddleware(c.JwtAuth.Secret, proxyHandler(payTarget, "/api/pay/create")))
	mux.HandleFunc("/api/pay/status/", customerMiddleware(c.JwtAuth.Secret, proxyHandler(payTarget, "/api/pay/status/")))
	mux.HandleFunc("/api/member/customer/profile", customerMiddleware(c.JwtAuth.Secret, proxyHandler(memberTarget, "/api/member/customer/profile")))

	// 上传和静态文件（需要鉴权）
	mux.HandleFunc("/api/signage/upload", jwtMiddleware(c.JwtAuth.Secret, proxyHandler("http://127.0.0.1:8084", "/api/signage/upload")))
	mux.HandleFunc("/uploads/signage/", proxyHandler("http://127.0.0.1:8084", "/uploads/signage/"))
	mux.HandleFunc("/api/menu/upload", jwtMiddleware(c.JwtAuth.Secret, proxyHandler(menuTarget, "/api/menu/upload")))
	mux.HandleFunc("/uploads/menu/", proxyHandler(menuTarget, "/uploads/menu/"))

	// 营收分析（需要鉴权）
	mux.HandleFunc("/api/order/expenses", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/expenses"))))
	mux.HandleFunc("/api/order/expenses/", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/expenses/"))))
	mux.HandleFunc("/api/order/invoices", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/invoices"))))
	mux.HandleFunc("/api/order/invoices/", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/invoices/"))))
	mux.HandleFunc("/api/order/analytics/overview", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/analytics/overview"))))
	mux.HandleFunc("/api/order/analytics/trend", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/analytics/trend"))))
	mux.HandleFunc("/api/order/analytics/category", jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(orderTarget, "/api/order/analytics/category"))))

	// 需要鉴权的路由
	for _, route := range c.Routes {
		target := route.Target
		path := route.Path
		mux.HandleFunc(path, jwtMiddleware(c.JwtAuth.Secret, permMiddleware(proxyHandler(target, path))))
	}

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("Gateway starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, corsMiddleware(mux)))
}

// JWT鉴权中间件
func jwtMiddleware(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"code":401,"msg":"请先登录"}`, http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwt.ParseToken(secret, tokenStr)
		if err != nil {
			http.Error(w, `{"code":401,"msg":"登录已过期，请重新登录"}`, http.StatusUnauthorized)
			return
		}

		r.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
		r.Header.Set("X-Shop-ID", fmt.Sprintf("%d", claims.ShopID))
		r.Header.Set("X-Role", claims.Role)

		next(w, r)
	}
}

// 顾客认证中间件
func customerMiddleware(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"code":401,"msg":"请先登录"}`, http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwt.ParseToken(secret, tokenStr)
		if err != nil {
			http.Error(w, `{"code":401,"msg":"登录已过期，请重新登录"}`, http.StatusUnauthorized)
			return
		}

		// 只接受 customer 角色
		if claims.Role != "customer" {
			http.Error(w, `{"code":403,"msg":"权限不足"}`, http.StatusForbidden)
			return
		}

		// UserID 在顾客 token 中实际是 memberID
		r.Header.Set("X-Member-ID", fmt.Sprintf("%d", claims.UserID))
		r.Header.Set("X-Shop-ID", fmt.Sprintf("%d", claims.ShopID))
		r.Header.Set("X-Role", claims.Role)

		next(w, r)
	}
}

// 权限检查中间件
func permMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get("X-Role")
		path := r.URL.Path
		method := r.Method

		if !checkPermission(role, path, method) {
			http.Error(w, `{"code":403,"msg":"权限不足"}`, http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

// 权限检查逻辑
func checkPermission(role, path, method string) bool {
	// admin 拥有所有权限
	if role == "admin" {
		return true
	}

	// 用户管理 - 仅 admin 可操作
	if strings.HasPrefix(path, "/api/user/users") {
		return false
	}

	// 通知 - 所有角色可读
	if strings.HasPrefix(path, "/api/notify/") && method == "GET" {
		return true
	}

	// 支付 - 收银员和店长可操作
	if strings.HasPrefix(path, "/api/pay/") {
		if role == "cashier" || role == "manager" {
			return true
		}
	}

	// 数据分析 - 管理员和店长
	if strings.HasPrefix(path, "/api/data/") {
		if role == "manager" {
			return true
		}
	}

	// 店长 - 除用户删除外的所有业务功能
	if role == "manager" {
		return true
	}

	// 收银员 - 订单、菜单(只读)、桌台、结账
	if role == "cashier" {
		if strings.HasPrefix(path, "/api/order/") {
			return true
		}
		if strings.HasPrefix(path, "/api/menu/") && method == "GET" {
			return true
		}
		return false
	}

	// 厨师 - 订单(只读+状态更新)、库存(只读)
	if role == "kitchen" {
		if strings.HasPrefix(path, "/api/order/orders") {
			if method == "GET" {
				return true
			}
			if strings.Contains(path, "/status") && method == "PUT" {
				return true
			}
		}
		if strings.HasPrefix(path, "/api/inventory/") && method == "GET" {
			return true
		}
		if strings.HasPrefix(path, "/api/menu/") && method == "GET" {
			return true
		}
		return false
	}

	// 服务员 - 订单、菜单、桌台、排队
	if role == "waiter" {
		if strings.HasPrefix(path, "/api/order/") {
			return true
		}
		if strings.HasPrefix(path, "/api/menu/") {
			return true
		}
		return false
	}

	return false
}

// 订单相关路由鉴权（顾客+员工均可访问）
func orderAuthMiddleware(secret string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"code":401,"msg":"请先登录"}`, http.StatusUnauthorized)
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwt.ParseToken(secret, tokenStr)
		if err != nil {
			http.Error(w, `{"code":401,"msg":"登录已过期，请重新登录"}`, http.StatusUnauthorized)
			return
		}

		r.Header.Set("X-Shop-ID", fmt.Sprintf("%d", claims.ShopID))
		r.Header.Set("X-Role", claims.Role)

		if claims.Role == "customer" {
			r.Header.Set("X-Member-ID", fmt.Sprintf("%d", claims.UserID))
		} else {
			r.Header.Set("X-User-ID", fmt.Sprintf("%d", claims.UserID))
		}

		next(w, r)
	}
}

// 反向代理
func proxyHandler(target, path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := url.Parse(target)
		if err != nil {
			http.Error(w, `{"code":500,"msg":"invalid target"}`, http.StatusInternalServerError)
			return
		}

		proxy := httputil.NewSingleHostReverseProxy(u)
		r.URL.Host = u.Host
		r.URL.Scheme = u.Scheme
		r.Host = u.Host
		proxy.ServeHTTP(w, r)
	}
}

// CORS中间件
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Member-ID")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
