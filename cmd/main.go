package main

import (
	hackaton_aeza_checker "aeza-checker"
	"aeza-checker/pkg/handler"
	models "aeza-checker/pkg/model"
	"aeza-checker/pkg/repository"
	"aeza-checker/pkg/service"
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

func main() {
	logrus.SetFormatter(new(logrus.JSONFormatter))

	// Попробуем загрузить .env из текущей или родительской папки
	if err := loadEnv(); err != nil {
		logrus.Warn("⚠️  .env file not found, using Docker environment variables")
	} else {
		logrus.Info("✅ .env file loaded successfully")
	}

	db := connectToPostgres()
	rdb := connectToRedis()

	runMigrations(db)

	repos := repository.NewRepository(db, rdb)
	services := service.NewService(repos, rdb)
	handlers := handler.NewHandler(services)

	// Контекст для graceful shutdown
	ctx, shutdown := waitForShutdown()
	defer shutdown()

	srv := new(hackaton_aeza_checker.Server)
	go func() {
		address := buildAppAddress()
		logrus.Infof("🚀 Starting server on %s", address)

		if err := srv.Run(address, handlers.InitRoutes()); err != nil && err != http.ErrServerClosed {
			logrus.Fatalf("❌ Error running HTTP server: %s", err)
		}
	}()

	logrus.Info("✅ Server started successfully")

	// Ждём сигнала через контекст
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logrus.Errorf("error during server shutdown: %s", err)
	}

	closeDB(db)
	closeRedis(rdb)

	logrus.Info("🟢 Application shutdown complete")
}

// ---------------------- .env Loader ----------------------

func loadEnv() error {
	if err := godotenv.Load("./.env"); err == nil {
		return nil
	}
	if err := godotenv.Load("../.env"); err == nil {
		return nil
	}
	return fmt.Errorf(".env not found")
}

// ---------------------- Postgres ----------------------

func connectToPostgres() *gorm.DB {
	requiredEnv := []string{
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER",
		"POSTGRES_DATABASE", "POSTGRES_PASSWORD", "POSTGRES_SSL_MODE",
	}

	for _, key := range requiredEnv {
		if os.Getenv(key) == "" {
			logrus.Fatalf("environment variable %s is required but not set", key)
		}
	}

	cfg := repository.Config{
		Host:     os.Getenv("POSTGRES_HOST"),
		Port:     os.Getenv("POSTGRES_PORT"),
		Username: os.Getenv("POSTGRES_USER"),
		DBName:   os.Getenv("POSTGRES_DATABASE"),
		SSLMode:  os.Getenv("POSTGRES_SSL_MODE"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
	}

	db, err := repository.NewPostgresDB(cfg)
	if err != nil {
		logrus.Fatalf("failed to initialize Postgres: %v", err)
	}

	logrus.Info("✅ Connected to Postgres")
	return db
}

// ---------------------- Redis ----------------------

func connectToRedis() *redis.Client {
	ctx := context.Background()
	dbNum := 0

	if s := os.Getenv("REDIS_DB"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			logrus.Warnf("invalid REDIS_DB '%s', defaulting to 0", s)
		} else {
			dbNum = n
		}
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       dbNum,
	})

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		logrus.Fatalf("failed to connect to Redis at %s:%s: %v",
			os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT"), err)
	}
	logrus.Infof("✅ Redis connected (%s)", pong)

	return rdb
}

// ---------------------- Shutdown helpers ----------------------

func waitForShutdown() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-quit
		logrus.Infof("🛑 Received signal %s, shutting down...", sig)
		cancel()
	}()

	return ctx, cancel
}

func closeDB(db *gorm.DB) {
	if db == nil {
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		logrus.Errorf("failed to get sql.DB from gorm: %s", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		logrus.Errorf("error closing DB connection: %s", err)
	} else {
		logrus.Info("🔒 PostgreSQL connection closed")
	}
}

func closeRedis(rdb *redis.Client) {
	if err := rdb.Close(); err != nil {
		logrus.Errorf("error closing Redis connection: %s", err)
	} else {
		logrus.Info("🔒 Redis connection closed")
	}
}

func buildAppAddress() string {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	// Всегда слушаем на всех интерфейсах
	return "0.0.0.0:" + port
}

func runMigrations(db *gorm.DB) {
	logrus.Info("Creating ENUM types...")

	err := db.Exec(`
        DO $$
			BEGIN
					-- ---------- agent_status ----------
					IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'agent_status') THEN
			CREATE TYPE agent_status AS ENUM ('active', 'offline');
			END IF;
			
					-- ---------- task_status ----------
					IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_status') THEN
			CREATE TYPE task_status AS ENUM ('pending', 'in_progress', 'done', 'error');
			END IF;
			
					-- ---------- task_type ----------
					IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'task_type') THEN
			CREATE TYPE task_type AS ENUM ('ping', 'http', 'tcp', 'dns', 'traceroute');
			END IF;
			
					-- ---------- check_type ----------
					IF EXISTS (SELECT 1 FROM pg_type WHERE typname = 'check_type') THEN
			ALTER TYPE check_type RENAME TO check_type_old;
			END IF;
			
			CREATE TYPE check_type AS ENUM (
						'ping',
						'http',
						'https',
						'tcp',
						'traceroute',
						'dns_a',
						'dns_aaaa',
						'dns_mx',
						'dns_ns',
						'dns_txt'
						);
			
			IF EXISTS (
						SELECT 1 FROM information_schema.columns
						WHERE table_name = 'tasks' AND column_name = 'checks'
					) THEN
			ALTER TABLE tasks
			ALTER COLUMN checks TYPE check_type[]
								USING checks::text::check_type[];
			END IF;
			
			DROP TYPE IF EXISTS check_type_old;
			END$$;
    `).Error
	if err != nil {
		logrus.Fatalf("failed to create ENUM types: %v", err)
	}

	logrus.Info("Running auto-migrations...")

	if err := db.AutoMigrate(
		&models.Agent{},
		&models.Task{},
		&models.Result{},
		&models.DailyMetric{},
	); err != nil {
		logrus.Fatalf("migration failed: %v", err)
	}

	logrus.Info("Auto-migrations completed successfully")
}
