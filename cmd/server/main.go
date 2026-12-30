package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pet_shop/intarnal/config"
	handler_orders "pet_shop/intarnal/handler/order"
	handler_products "pet_shop/intarnal/handler/product"
	handler_users "pet_shop/intarnal/handler/user"
	"pet_shop/intarnal/migrate"
	repository_orders "pet_shop/intarnal/repository/order"
	repository_products "pet_shop/intarnal/repository/product"
	repository_users "pet_shop/intarnal/repository/user"
	service_orders "pet_shop/intarnal/service/order"
	service_products "pet_shop/intarnal/service/product"
	service_users "pet_shop/intarnal/service/user"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	pool, err := connectDB(cfg.DSN())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := migrate.Up(pool, cfg.MigrationsPath); err != nil {
		log.Fatalf("migrations: %v", err)
	}

	productRepo := repository_products.NewProductRepository(pool)
	userRepo := repository_users.NewUserRepository(pool)
	orderRepo := repository_orders.NewOrderRepository(pool)

	productSvc := service_products.NewProductService(productRepo)
	userSvc := service_users.NewUserService(userRepo)
	orderSvc := service_orders.NewOrderService(orderRepo, userSvc)

	productHandler := handler_products.NewProductHandler(productSvc)
	userHandler := handler_users.NewUserHandler(userSvc)
	orderHandler := handler_orders.NewOrderHandler(orderSvc)

	app := fiber.New()
	handler_products.RegisterProductRoutes(app, productHandler, cfg.AuthUser, cfg.AuthPassword)
	handler_users.RegisterUserRoutes(app, userHandler, cfg.AuthUser, cfg.AuthPassword)
	handler_orders.RegisterOrderRoutes(app, orderHandler, cfg.AuthUser, cfg.AuthPassword)

	go func() {
		addr := ":" + cfg.HTTPPort
		log.Printf("listening on %s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func connectDB(dsn string) (*pgxpool.Pool, error) {
	var lastErr error
	for i := 0; i < 30; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pool, err := pgxpool.New(ctx, dsn)
		if err != nil {
			lastErr = err
			cancel()
		} else if err := pool.Ping(ctx); err != nil {
			pool.Close()
			lastErr = err
			cancel()
		} else {
			cancel()
			return pool, nil
		}
		time.Sleep(time.Second)
	}
	return nil, lastErr
}
