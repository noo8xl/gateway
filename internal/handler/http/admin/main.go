package http

import (
	authPb "example.com/gen/auth"
	catalogPb "example.com/gen/catalog"
	cdnPb "example.com/gen/cdn"
	customerPb "example.com/gen/customer"
	notificationsPb "example.com/gen/notifications"
	ordersPb "example.com/gen/orders"
)

type AdminHandler struct {
	AuthServiceClient         authPb.AuthServiceClient
	CDNServiceClient          cdnPb.CDNServiceClient
	CatalogServiceClient      catalogPb.CatalogServiceClient
	CustomerServiceClient     customerPb.CustomerServiceClient
	NotificationServiceClient notificationsPb.NotificationsServiceClient
	OrdersServiceClient       ordersPb.OrdersServiceClient
	// PromotionsServiceClient promotionsPb.PromotionsServiceClient
}

func NewAdminHandler(
	authClient authPb.AuthServiceClient, catalogClient catalogPb.CatalogServiceClient,
	cdnClient cdnPb.CDNServiceClient, customerClient customerPb.CustomerServiceClient,
	notificationClient notificationsPb.NotificationsServiceClient,
	ordersClient ordersPb.OrdersServiceClient,
	// promotionsClient promotionsPb.PromotionsServiceClient,
) *AdminHandler {
	return &AdminHandler{
		AuthServiceClient:         authClient,
		CDNServiceClient:          cdnClient,
		CatalogServiceClient:      catalogClient,
		CustomerServiceClient:     customerClient,
		NotificationServiceClient: notificationClient,
		OrdersServiceClient:       ordersClient,
		// PromotionsServiceClient: promotionsClient,
	}
}
