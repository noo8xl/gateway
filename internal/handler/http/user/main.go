package http

import (
	redis "example.com/gateway/internal/repository/redis"
	authPb "example.com/gen/auth"
	catalogPb "example.com/gen/catalog"
	cdnPb "example.com/gen/cdn"
	customerPb "example.com/gen/customer"
	notificationsPb "example.com/gen/notifications"
	ordersPb "example.com/gen/orders"
)

type UserHandler struct {
	AuthServiceClient         authPb.AuthServiceClient
	CDNServiceClient          cdnPb.CDNServiceClient
	CatalogServiceClient      catalogPb.CatalogServiceClient
	CustomerServiceClient     customerPb.CustomerServiceClient
	NotificationServiceClient notificationsPb.NotificationsServiceClient
	OrdersServiceClient       ordersPb.OrdersServiceClient
	// PromotionsServiceClient promotionsPb.PromotionsServiceClient
	RedisService *redis.RedisService
}

func NewUserHandler(
	authClient authPb.AuthServiceClient, catalogClient catalogPb.CatalogServiceClient,
	cdnClient cdnPb.CDNServiceClient, customerClient customerPb.CustomerServiceClient,
	notificationClient notificationsPb.NotificationsServiceClient,
	ordersClient ordersPb.OrdersServiceClient,
	// promotionsClient promotionsPb.PromotionsServiceClient,
) *UserHandler {
	cs := redis.New()
	return &UserHandler{
		AuthServiceClient:         authClient,
		CDNServiceClient:          cdnClient,
		CatalogServiceClient:      catalogClient,
		CustomerServiceClient:     customerClient,
		NotificationServiceClient: notificationClient,
		OrdersServiceClient:       ordersClient,
		// PromotionsServiceClient: promotionsClient,
		RedisService: cs,
	}
}
