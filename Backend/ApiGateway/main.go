package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/time/rate"
)

var routes = map[string]string{
	"/users/": "http://localhost:8081",
	"/payment/": "http://localhost:8082",
}

var JwtSecret = []byte(os.Getenv("JWT_SECRET"))

func newProxy(target string) *httputil.ReverseProxy{
	u, err := url.Parse(target)
	if err != nil{
		log.Fatal(err)
	}
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest){
			r.SetURL(u)
			r.SetXForwarded()
		},
		Transport: &http.Transport{
			DialContext: (&net.Dialer{Timeout: 3 * time.Second}).DialContext,
			MaxIdleConnsPerHost: 150,
			IdleConnTimeout: 90 * time.Second,
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, "service not available",
		http.StatusBadGateway)
		},
	}
}

func logging(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Println(r.Method, r.URL.Path, time.Since(start))
	})
}

var(
	mu sync.Mutex
	limiters = map[string]*rate.Limiter{}
)

func rateLimit(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		mu.Lock()
		lim, ok := limiters[ip]
		if !ok {
			lim = rate.NewLimiter(10, 20)
			limiters[ip] = lim
		}
		mu.Unlock()
		if !lim.Allow(){
			http.Error(w, "Too many requests!", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isPublic(r *http.Request) bool {
	switch r.URL.Path {
	case "/health", "/api/users/register", "/api/users/login":
		return true
	}
	return false
}

func auth(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")

		if(isPublic(r)){
			next.ServeHTTP(w, r)
			return
		}

		tokenStr, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if(!found || tokenStr == ""){
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		claims := &jwt.RegisteredClaims{}

		_, err := jwt.ParseWithClaims(tokenStr, claims, func(t * jwt.Token) (any, error) {
			return JwtSecret, nil
		},
		
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
			)
		if(err != nil){
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		r.Header.Set("X-User-ID", claims.Subject)

		next.ServeHTTP(w, r)
	})
}

var allowedOrigins = map[string]bool{
	"http://localhost:5173": true,
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		w.Header().Add("Vary", "Origin")

		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler{
	for i := len(mws)-1 ; i >= 0 ; i--{
		h = mws[i](h)
	}
	return h
}

func main(){
	mux := http.NewServeMux()
	
	for prefix, target := range routes{
		mux.Handle("/api"+prefix, http.StripPrefix("/api", newProxy(target)))
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})
	handler := chain(mux, cors, logging, rateLimit, auth)

	srv := &http.Server{
		Addr: ":8000",
		Handler: handler,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout: 120 * time.Second,
	}

	go func ()  {
		log.Println("listening on :8000")
		if err := srv.ListenAndServe(); err != http.ErrServerClosed{
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<- stop

	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}