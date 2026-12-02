package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/time/rate"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	userv1 "AyBackend/gen/user/v1"
	threadv1 "AyBackend/gen/thread/v1"
	otheruserv1 "AyBackend/gen/otherUser"
	additionaluserinfov1 "AyBackend/gen/additionalUserInfo"
)

var JwtSecret []byte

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
	case "/health", "/api/users/register", "/api/users/login", "/api/users/refresh", "/api/users/logout":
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
		
		jwt.WithIssuer("ay-user-service"),
		jwt.WithLeeway(30 * time.Second),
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
			w.Header().Set("Access-Control-Allow-Credentials", "true")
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

func newGatewayMux(ctx context.Context)(*runtime.ServeMux, []*grpc.ClientConn){
	gw := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{UseProtoNames: false, EmitUnpopulated: true},
			UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
		}),
		runtime.WithIncomingHeaderMatcher(func(k string) (string, bool){
			if strings.EqualFold(k, "X-User-ID"){
				return "x-user-id", true 
			}
			return runtime.DefaultHeaderMatcher(k)
		}),
		runtime.WithErrorHandler(func(ctx context.Context, _ *runtime.ServeMux, _ runtime.Marshaler,
			w http.ResponseWriter, _ *http.Request, err error){
				st := status.Convert(err)
				http.Error(w, st.Message(), runtime.HTTPStatusFromCode(st.Code()))
			}),
		runtime.WithForwardResponseOption(func(ctx context.Context, w http.ResponseWriter, m proto.Message) error {
			var refresh string
			switch r := m.(type) {
				case *userv1.LoginResponse:
					refresh, r.RefreshToken = r.RefreshToken, ""
				case *userv1.RefreshResponse:
					refresh, r.RefreshToken = r.RefreshToken, ""
				case *userv1.LogoutResponse:
					http.SetCookie(w, &http.Cookie{Name: "refresh_token", Value: "", Path: "/api/users",
				MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
				return nil
			}
			if refresh != "" {
				http.SetCookie(w, &http.Cookie{
				Name: "refresh_token", Value: refresh, Path: "/api/users",
				MaxAge: int((10 * 24 * time.Hour).Seconds()), 
				HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
			})
			}
			return nil
		}),
		runtime.WithMetadata(func(ctx context.Context, r *http.Request) metadata.MD {
			if c, err := r.Cookie("refresh_token"); err == nil {
				return metadata.Pairs("refresh-token", c.Value)
			}
			return nil
		}),
	)
	userConn, err := grpc.NewClient("localhost:9081",
	grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal(err)
	}
	if err := userv1.RegisterUserServiceHandler(ctx, gw, userConn); err != nil {
		log.Fatal(err)
	}

	threadConn, err := grpc.NewClient("localhost:9082",
	grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal(err)
	}
	if err := threadv1.RegisterThreadServiceHandler(ctx, gw, threadConn); err != nil {
		log.Fatal(err)
	}

	otherUserConn, err := grpc.NewClient("localhost:9083",
	grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal(err)
	}
	if err := otheruserv1.RegisterOtherUserServiceHandler(ctx, gw, otherUserConn); err != nil {
		log.Fatal(err)
	}

	additionalUserConn, err := grpc.NewClient("localhost:9084",
	grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err != nil {
		log.Fatal(err)
	}
	if err := additionaluserinfov1.RegisterAdditionalUserInfoServiceHandler(ctx, gw, additionalUserConn); err != nil {
		log.Fatal(err)
	}

	return gw, []*grpc.ClientConn{userConn, threadConn, otherUserConn, additionalUserConn}
}

func main(){
	JwtSecret = []byte(os.Getenv("JWT_SECRET"))

	if len(JwtSecret) < 32 {
		log.Fatal("JWT_SECRET missing or too short!")
	}

	gw, conns := newGatewayMux(context.Background())
	defer func(){
		for _, c := range conns {
			c.Close()
		}
	}()
	
	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", gw))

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