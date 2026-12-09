package api

import (
	"time"

	"mini-advertisement-api/api/handlers"
	"mini-advertisement-api/api/middlewares"
	"mini-advertisement-api/modules/ads"
	"mini-advertisement-api/modules/auth"
	"mini-advertisement-api/modules/products"
	"mini-advertisement-api/modules/users"
	"mini-advertisement-api/pkg/fileupload"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewApp(repository *gorm.DB, cld *cloudinary.Cloudinary, jwtConfig middlewares.JWTConfig) *fiber.App {
	var (
		app      = fiber.New()
		uploader = &fileupload.CloudinaryUploader{Cld: cld}

		authService    = auth.New(repository)
		userService    = users.New(repository)
		productService = products.New(repository)
		adService      = ads.New(repository)

		authHandler    = handlers.NewAuth(authService, jwtConfig)
		usersHandler   = handlers.NewUsers(userService, uploader)
		productHandler = handlers.NewProducts(productService)
		adHandler      = handlers.NewAds(adService, uploader)
	)

	logger, _ := zap.NewProduction()
	defer logger.Sync()

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	jwtMiddleware := jwtConfig.Init()

	app.Use(logMiddleware.Init())
	app.Use(helmet.New()) // menambahkan header keamanan HTTP

	authRoutes := app.Group("/api/v1/auth")
	authRoutes.Post("/register", middlewares.RateLimiter(10, time.Minute), middlewares.ValidateBody(&auth.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login", middlewares.RateLimiter(10, time.Minute), middlewares.ValidateBody(&auth.LoginRequest{}), authHandler.Login)

	userRoutes := app.Group("/api/v1", jwtMiddleware, middlewares.VerifyToken())
	userRoutes.Get("/profile", usersHandler.GetProfile)
	userRoutes.Patch("/profile/edit", middlewares.ValidateBody(&users.EditProfileRequest{}), usersHandler.EditProfile)

	productRoutes := app.Group("api/v1", jwtMiddleware, middlewares.VerifyToken())
	productRoutes.Get("/products", productHandler.GetAll)
	productRoutes.Get("/products/:id", productHandler.GetById)
	productRoutes.Post("/products", middlewares.VerifyAdmin(), middlewares.ValidateBody(&products.ProductRequest{}), productHandler.Create)
	productRoutes.Patch("/products/:id", middlewares.VerifyAdmin(), middlewares.ValidateBody(&products.ProductRequest{}), productHandler.Update)
	productRoutes.Delete("/products/:id", middlewares.VerifyAdmin(), productHandler.Delete)

	adRoutes := app.Group("api/v1", jwtMiddleware, middlewares.VerifyToken())
	adRoutes.Get("/ads", adHandler.GetAll)
	adRoutes.Get("/ads/info", adHandler.GetInfo)
	adRoutes.Get("/ads/:id", adHandler.GetById)
	adRoutes.Post("/ads", middlewares.VerifyAdmin(), middlewares.ValidateBody(&ads.AdRequest{}), adHandler.Create)
	adRoutes.Patch("/ads/:id", middlewares.VerifyAdmin(), middlewares.ValidateBody(&ads.AdRequest{}), adHandler.Update)
	adRoutes.Delete("/ads/:id", middlewares.VerifyAdmin(), adHandler.Delete)

	return app
}
