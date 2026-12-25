package rprocessor

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"

	"github.com/mahkamovvlad/catalog-service/internal/app/config/section"
	rhandler "github.com/mahkamovvlad/catalog-service/internal/app/handler/http"
	"github.com/mahkamovvlad/catalog-service/internal/app/processor"
	"github.com/mahkamovvlad/catalog-service/internal/app/util"
	"github.com/mahkamovvlad/catalog-service/internal/pkg/http/httph"
	"github.com/mahkamovvlad/catalog-service/internal/pkg/http/mzerolog"
)

type httpProc struct {
	server http.Server
	addr   string
}

func NewHTTP(
	hHealth rhandler.Health,
	hCategory rhandler.Category,
	hProduct rhandler.Product,
	cfg section.ProcessorWebServer,
) processor.Processor {
	r := mux.NewRouter()
	r.NotFoundHandler = http.HandlerFunc(handlerNotFound)

	r.Use(
		httph.NewErrorMiddleware(),
		mzerolog.NewMeddleware(
			mzerolog.WithSkipper(util.IsFilteredHttpRoute),
		),
	)

	vGenericRegHealthCheck(r, hHealth)

	rV1 := r.PathPrefix("/v1").Subrouter()
	v1RegCategoryHandler(rV1, hCategory)
	v1RegProductHandler(rV1, hProduct)

	_ = r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		if path != "" && len(methods) > 0 {
			log.Info().Strs("methods", methods).Str("path", path).Msg("Route regestered")
		}
		return nil
	})

	p := httpProc{addr: fmt.Sprintf(":%d", cfg.ListenPort)}
	p.server.Handler = r

	return &p
}

func (p *httpProc) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	lc := net.ListenConfig{}
	l, err := lc.Listen(ctx, "tcp", p.addr)
	if err != nil {
		log.Fatal().Err(err).Str("addr", p.addr).Msg("Failed to start listening TCP address")
	}

	log.Info().Str("addr", p.addr).Msg("Listening of TCP addr for HTTP server has been started")

	go p.serve(l)

	processor.WatchForShutdown(ctx, wg, processor.CloserFunc(l.Close))

	serverShutdown := processor.NewCloserContextFunc(
		func(ctx context.Context) error {
			return p.server.Shutdown(ctx)
		},
		context.Background(),
		5*time.Second,
	)

	processor.WatchForShutdown(ctx, wg, serverShutdown)
}

func (p *httpProc) serve(l net.Listener) {
	_ = p.server.Serve(l)
}
