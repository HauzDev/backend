package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"hauz.dev/api/db"
	db_helpers "hauz.dev/api/db/helpers"
	"hauz.dev/api/extra"
	"hauz.dev/api/extra/media"
	"hauz.dev/api/routes"
	"hauz.dev/api/routes/shared"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Erro tentando carregar o arquivo .env.")
	}

	if db.GetDB().Error != nil {
		panic("Não conseguiu se conectar ao Banco de Dados.")
	}

	extra.SnowflakeBootstrap()
	extra.SetupProductionMode()
	if err := extra.CheckProductionConfig(); err != nil {
		log.Fatal(err)
	}
	if err := db_helpers.EncryptGithubSecrets(db.GetWriteDB()); err != nil {
		log.Fatal("Erro cifrando os secrets do GitHub: ", err)
	}

	// Redis guarda os req_id de captcha/OTP/passkey. Sem ele essas verificações respondem erro 6.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	if err := extra.Redis().Ping(ctx).Err(); err != nil {
		log.Println("Aviso: não conseguiu se conectar ao Redis:", err)
	}
	cancel()

	db_helpers.StartEventReminderJob()
	db_helpers.StartPollEndJob()
	shared.StartDigestJob()
	db_helpers.StartReputationJob()
	db_helpers.StartInterestPurgeJob()
	if err := media.ConfigError(); err != nil {
		log.Println("Aviso: envio de imagens desativado:", err)
	} else {
		db_helpers.StartMediaPurgeJob(media.Remove)
	}
	if err := media.FFmpegError(); err != nil {
		log.Println("Aviso: envio de vídeos desativado:", err)
	}

	// Em modo debug o Gin escreve os cabeçalhos (com o cookie de sessão) no log de um panic.
	if extra.IsProduction {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	// Sem a query string no log: ela leva o código do login social.
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}), gin.Recovery())
	// Atrás de proxy/CDN, configure TRUSTED_PROXIES: sem isso todos têm o IP do proxy e os limites por IP
	// viram um limite global.
	if err := router.SetTrustedProxies(extra.TrustedProxies()); err != nil {
		log.Fatal("TRUSTED_PROXIES inválido: ", err)
	}
	routes.RegisterRoutes(router)
	server := &http.Server{
		Addr:              "0.0.0.0:8080",
		Handler:           routes.LimitBodies(router),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
