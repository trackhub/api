package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/trackhub/api/graph"
	"github.com/trackhub/api/graph/generated"
	"github.com/trackhub/api/telemetry"
)

// Defining the Graphql handler
func graphqlHandler() gin.HandlerFunc {
	// NewExecutableSchema and Config are in the generated.go file
	// Resolver is in the resolver.go file
	h := handler.NewDefaultServer(
		generated.NewExecutableSchema(
			generated.Config{
				Resolvers: &graph.Resolver{
					DB: graph.InitDB(
						os.Getenv("SQL_USER"),
						os.Getenv("SQL_PASS"),
						os.Getenv("SQL_DATABASE"),
						os.Getenv("SQL_HOST"),
					),
				},
			},
		),
	)

	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

// Defining the Playground handler
func playgroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL", "/query")

	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	godotenv.Load()

	serviceName := os.Getenv("OTEL_SERVICE_NAME")
	if serviceName == "" {
		serviceName = "trackhub-api"
	}
	shutdownTelemetry, err := telemetry.Init(context.Background(), serviceName)
	if err != nil {
		log.Printf("OpenTelemetry is unavailable; continuing without tracing: %v", err)
	} else {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := shutdownTelemetry(ctx); err != nil {
				log.Printf("unable to shut down OpenTelemetry: %v", err)
			}
		}()
	}

	r := gin.Default()
	r.Use(otelgin.Middleware(serviceName))

	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	r.Use(cors.New(corsConfig))

	g := r.Group("/")

	g.POST("/query", graphqlHandler())
	r.GET("/", playgroundHandler())

	if err := r.Run(":" + os.Getenv("PORT")); err != nil {
		log.Fatal("unable to start server: ", err)
	}
}
