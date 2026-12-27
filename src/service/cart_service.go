
package service

import (
    "context"
    "fmt"
    "strings"

    "github.com/shopivo/cart-service/src/client"
    "github.com/shopivo/cart-service/src/model"
    "github.com/shopivo/cart-service/src/repository"
    "go.mongodb.org/mongo-driver/v2/bson"
)

type CartService struct {
    repository    *repository.CartRepository
    productClient *client.ProductClient
    userClient    *client.UserClient
}

func NewCartService(
    repository *repository.CartRepository,
    productClient *client.ProductClient,
    userClient *client.UserClient,
) *CartService {
    return &CartService{
        repository:    repository,
        productClient: productClient,
        userClient:    userClient,
    }
}

// GetAuthenticatedUser retrieves the authenticated user
// from the Auth service using the Bearer token.
func (s *CartService) GetAuthenticatedUser(
    ctx context.Context,
    token string,
) (*client.User, error) {

    token = strings.TrimSpace(token)

    if token == "" {
        return nil, fmt.Errorf("authorization token is required")
    }

    user, err := s.userClient.GetProfile(ctx, token)
    if err != nil {
        return nil, fmt.Errorf("failed to authenticate user: %w", err)
    }

    if user.ID == "" {
        return nil, fmt.Errorf("invalid user profile")
    }

    return user, nil
}

// GetCart retrieves or creates a user's cart.
func (s *CartService) GetCart(
    ctx context.Context,
    userID string,
) (*model.Cart, error) {

    if userID == "" {
        return nil, fmt.Errorf("user ID is required")
    }

    cart, err := s.repository.FindByUserID(ctx, userID)
    if err != nil {
        return nil, err
    }

    if cart == nil {
        cart = &model.Cart{
            ID:     bson.NewObjectID(),
            UserID: userID,
            Items:  []model.CartItem{},
        }

        if err := s.repository.Create(ctx, cart); err != nil {
            return nil, err
        }
    }

    return cart, nil
}

// AddItem validates the product and adds it to the user's cart.
func (s *CartService) AddItem(
    ctx context.Context,
    userID string,
    productID string,
    quantity int,
) (*model.Cart, error) {

    if userID == "" {
        return nil, fmt.Errorf("user ID is required")
    }

    if productID == "" {
        return nil, fmt.Errorf("product ID is required")
    }

    if quantity <= 0 {
        return nil, fmt.Errorf("quantity must be greater than zero")
    }

    // Retrieve product details from Product service.
    product, err := s.productClient.GetProduct(ctx, productID)
    if err != nil {
        return nil, fmt.Errorf("failed to retrieve product: %w", err)
    }

    if product == nil {
        return nil, fmt.Errorf("product not found")
    }

    if product.Stock < quantity {
        return nil, fmt.Errorf("not enough stock")
    }

    // Retrieve or create user's cart.
    cart, err := s.GetCart(ctx, userID)
    if err != nil {
        return nil, err
    }

    // Check whether the product already exists.
    for i := range cart.Items {
        if cart.Items[i].ProductID == productID {

            newQuantity := cart.Items[i].Quantity + quantity

            if newQuantity > product.Stock {
                return nil, fmt.Errorf("not enough stock")
            }

            cart.Items[i].Quantity = newQuantity
            cart.Items[i].Price = product.Price
            cart.Items[i].Name = product.Name

            return cart, s.repository.Replace(ctx, cart)
        }
    }

    // Add new product to cart.
    cart.Items = append(cart.Items, model.CartItem{
        ProductID: product.ID,
        Name:      product.Name,
        Price:     product.Price,
        Quantity:  quantity,
    })

    return cart, s.repository.Replace(ctx, cart)
}

// RemoveItem removes a product from the user's cart.
func (s *CartService) RemoveItem(
    ctx context.Context,
    userID string,
    productID string,
) (*model.Cart, error) {

    if userID == "" {
        return nil, fmt.Errorf("user ID is required")
    }

    if productID == "" {
        return nil, fmt.Errorf("product ID is required")
    }

    cart, err := s.GetCart(ctx, userID)
    if err != nil {
        return nil, err
    }

    filtered := make([]model.CartItem, 0, len(cart.Items))

    for _, item := range cart.Items {
        if item.ProductID != productID {
            filtered = append(filtered, item)
        }
    }

    cart.Items = filtered

    return cart, s.repository.Replace(ctx, cart)
}

func (s *CartService) ClearCart(
    ctx context.Context,
    userID string,
) error {
    cart, err := s.repository.FindByUserID(ctx, userID)
    if err != nil {
        return fmt.Errorf("failed to find cart: %w", err)
    }

    if cart == nil {
        return fmt.Errorf("cart not found")
    }

    return s.repository.Clear(ctx, userID)
}