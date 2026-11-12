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
	"string"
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
		}
		mu.Unlock()
		if !lim.Allow(){
			http.Error(w, "Too many request!", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isPublic(r *http.Request) bool {
	if(r.URL.Path == "./health"){
		return true
	}else if(r.URL.Path == "./users/register"){
		return true
	}else if(r.URL.Path == "./users/login"){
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

		tokenStr, found := strings.CutPrefix(r.Header.Get("Autorization"), "Bearer")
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

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler{
	for i := len(mws)-1 ; i >= 0 ; i--{
		h = mws[i](h)
	}
	return h
}

func main(){
	mux := http.NewServeMux() 
}